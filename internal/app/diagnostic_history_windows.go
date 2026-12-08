// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"context"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/windows"
	"nacht/internal/evidence"
)

type historyFilter struct{ channel, predicate string }

type scopedEvent struct {
	event                             evidence.EventRecord
	category, entity, label, instance string
	pciComponent                      string
}

func collectTaskHistory(ctx context.Context, _ *App) ([]evidence.DiagnosticRow, error) {
	return collectHistory(ctx, []historyFilter{
		{"Microsoft-Windows-TaskScheduler/Operational", "Provider[@Name='Microsoft-Windows-TaskScheduler'] and (EventID=100 or EventID=101 or EventID=102 or EventID=103 or EventID=106 or EventID=140)"},
		{"Security", "Provider[@Name='Microsoft-Windows-Security-Auditing'] and (EventID=4698 or EventID=4702)"},
	}, false)
}

func collectServicingHistory(ctx context.Context, _ *App) ([]evidence.DiagnosticRow, error) {
	return collectHistory(ctx, []historyFilter{
		{"System", "Provider[@Name='Microsoft-Windows-WindowsUpdateClient'] and (EventID=19 or EventID=20 or EventID=21 or EventID=25 or EventID=31 or EventID=43 or EventID=44)"},
		{"Setup", "Provider[@Name='Microsoft-Windows-Servicing']"},
	}, false)
}

func collectFailureHistory(ctx context.Context, _ *App) ([]evidence.DiagnosticRow, error) {
	return collectHistory(ctx, []historyFilter{
		{"System", "(Provider[@Name='Microsoft-Windows-WHEA-Logger'] and (EventID=1 or EventID=17 or EventID=18 or EventID=19 or EventID=20 or EventID=46 or EventID=47)) or (Provider[@Name='Display'] and EventID=4101) or (Provider[@Name='Microsoft-Windows-Kernel-Power'] and EventID=41) or (Provider[@Name='User32'] and EventID=1074) or (Provider[@Name='Microsoft-Windows-Kernel-General'] and EventID=12)"},
		{"Application", "(Provider[@Name='Windows Error Reporting'] and EventID=1001) or (Provider[@Name='Application Error'] and EventID=1000)"},
	}, true)
}

func collectHistory(ctx context.Context, filters []historyFilter, cluster bool) ([]evidence.DiagnosticRow, error) {
	host, _ := os.Hostname()
	rows := []evidence.DiagnosticRow{}
	var entries []scopedEvent
	seen := map[string]bool{}
	end := time.Now().UTC()
	window := evidence.EventWindow{Start: end.Add(-7 * 24 * time.Hour), End: end}
	var failure error
	for _, filter := range filters {
		request, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
		state := evidence.EventChannel{Channel: filter.channel, Limit: 128}
		name := windows.StringToUTF16Ptr(filter.channel)
		if request.Err() == nil {
			state.Enabled, _ = eventChannelEnabled(name)
		}
		xpath := fmt.Sprintf("*[System[(%s) and TimeCreated[@SystemTime >= '%s' and @SystemTime <= '%s']]]",
			filter.predicate, eventQueryTime(window.Start), eventQueryTime(window.End))
		var current scopedEvent
		queryEventScope(request, name, window, &state, host, xpath, func(raw, channel, hostname string, t time.Time) (evidence.EventRecord, error) {
			record, err := normalizeEvent(raw, channel, hostname, t)
			if err != nil {
				return record, err
			}
			current = interpretScopedEvent(raw, record)
			return record, nil
		}, func(record evidence.EventRecord) {
			if seen[record.Identity] {
				return
			}
			seen[record.Identity] = true
			state.Count++
			if current.category != "" && record.LocalOrigin {
				entries = append(entries, current)
			}
		}, func() {
			publishDiagnostic(ctx, append(rows[:len(rows):len(rows)], eventFacts(entries)...))
		})
		cancel()
		row := factRow(filter.channel)
		fact(row, "kind", "channel_coverage")
		fact(row, "window_start_utc", window.Start.Format(time.RFC3339))
		fact(row, "window_end_utc", window.End.Format(time.RFC3339))
		fact(row, "maximum_records", state.Limit)
		fact(row, "matched_records", state.Count)
		fact(row, "malformed_records", state.Malformed)
		fact(row, "query_complete_for_retained_records", state.Complete)
		fact(row, "truncated", state.Truncated)
		row.Reason, row.Native = state.Reason, state.Native
		if row.Reason.Valid() && failure == nil {
			failure = row.Reason
		}
		rows = append(rows, row)
		publishDiagnostic(ctx, append(rows[:len(rows):len(rows)], eventFacts(entries)...))
	}
	slices.SortFunc(entries, func(a, b scopedEvent) int { return a.event.Created.Compare(b.event.Created) })
	if cluster {
		rows = append(rows, failureEpisodes(entries)...)
	}
	return append(rows, eventFacts(entries)...), failure
}

func interpretScopedEvent(raw string, r evidence.EventRecord) scopedEvent {
	out := scopedEvent{event: r}
	var fields eventXML
	if xml.Unmarshal([]byte(raw), &fields) != nil {
		return out
	}
	values := map[string]string{}
	for _, entry := range fields.Fields {
		switch entry.Name {
		case "TaskName", "InstanceId", "TaskInstanceId", "AppName", "AppVersion", "AppPath", "EventName", "P1", "P2", "param1", "VendorID", "DeviceID", "Bus", "Device", "Function", "Segment", "ValidBits", "updateGuid", "updateRevisionNumber", "errorCode":
			if _, duplicate := values[entry.Name]; !duplicate && len(entry.Value) <= 512 {
				values[entry.Name] = strings.TrimSpace(entry.Value)
			} else {
				values[entry.Name] = ""
			}
		}
	}
	switch r.Channel {
	case "Microsoft-Windows-TaskScheduler/Operational":
		if r.Provider != "Microsoft-Windows-TaskScheduler" {
			break
		}
		out.category = map[uint32]string{100: "task_started", 101: "task_start_failed", 102: "task_completed", 103: "task_execution_failed", 106: "task_registered", 140: "task_modified"}[r.ID]
	case "Security":
		if r.Provider == "Microsoft-Windows-Security-Auditing" && (r.Version == nil || *r.Version <= 1) {
			out.category = map[uint32]string{4698: "task_registered", 4702: "task_modified"}[r.ID]
		}
	case "Application":
		if r.Provider == "Windows Error Reporting" && r.ID == 1001 {
			if eventName := values["EventName"]; eventName == "APPCRASH" || eventName == "BEX" || eventName == "BEX64" || eventName == "MoAppCrash" {
				out.category = "reported_application_failure"
				name, version := values["P1"], values["P2"]
				if name != "" && version != "" && filepath.Base(name) == name {
					out.label = safeFact(name, 128)
					out.entity = privateIdentity("application", name+"/"+version)
				}
			}
		} else if r.Provider == "Application Error" && r.ID == 1000 {
			out.category = "application_failure"
			if exe := values["AppPath"]; exe != "" && values["AppVersion"] != "" {
				out.label = filepath.Base(exe)
				out.entity = privateIdentity("application", exe+"/"+values["AppVersion"])
			}
		}
	case "System":
		switch {
		case r.Provider == "Microsoft-Windows-WHEA-Logger":
			out.category = "hardware_error_report"
			if key := wheaPCIIdentity(values); key != "" {
				out.entity = key
			}
			if r.ID == 17 && r.Version != nil && *r.Version <= 1 &&
				strings.EqualFold(r.ProviderGUID, "{C26C4F3C-3F66-4E99-8F8A-39405CFED220}") {
				out.pciComponent = wheaPCIComponent(values)
			}
		case r.Provider == "Display" && r.ID == 4101:
			out.category = "display_recovery"
			if driver := values["param1"]; driver != "" && filepath.Base(driver) == driver {
				out.label = safeFact(driver, 80)
				out.entity = privateIdentity("display-driver", driver)
			}
		case r.Provider == "Microsoft-Windows-Kernel-Power" && r.ID == 41:
			out.category = "unattributed_restart"
		case r.Provider == "Microsoft-Windows-Kernel-General" && r.ID == 12 && r.Version != nil && *r.Version == 0 &&
			strings.EqualFold(r.ProviderGUID, "{A68CA8B7-004F-D7B6-A698-07E2DE0F1F5D}"):
			out.category = "boot_started"
		case r.Provider == "User32" && r.ID == 1074:
			out.category = "planned_transition_requested"
		case r.Provider == "Microsoft-Windows-WindowsUpdateClient":
			out.category = "windows_update_history"
			if id := updateGUID(values["updateGuid"]); id != "" {
				out.entity = id
				if n, err := strconv.ParseUint(values["updateRevisionNumber"], 10, 32); err == nil {
					out.instance = fmt.Sprint(n)
				}
			}
		}
	case "Setup":
		if r.Provider == "Microsoft-Windows-Servicing" {
			out.category = "servicing_history"
		}
	}
	if strings.HasPrefix(out.category, "task_") {
		if name := values["TaskName"]; name != "" {
			out.entity = privateIdentity("task", name)
		}
		out.instance = safeGUID(values["TaskInstanceId"])
		if out.instance == "" {
			out.instance = safeGUID(values["InstanceId"])
		}
	}
	return out
}

func wheaPCIIdentity(values map[string]string) string {
	keys := []string{"VendorID", "DeviceID", "Bus", "Device", "Function"}
	parts := make([]string, len(keys))
	for i, key := range keys {
		value, err := strconv.ParseUint(strings.ToLower(values[key]), 0, 16)
		if err != nil {
			return ""
		}
		parts[i] = fmt.Sprintf("%x", value)
	}
	return "pci-observation-" + strings.Join(parts, "-")
}

func wheaPCIComponent(values map[string]string) string {
	valid, err := strconv.ParseUint(values["ValidBits"], 0, 64)
	if err != nil || valid&(1<<3) == 0 {
		return ""
	}
	var fields [6]uint64
	for i, field := range []string{"Segment", "Bus", "Device", "Function", "VendorID", "DeviceID"} {
		value, err := strconv.ParseUint(values[field], 0, 16)
		if err != nil {
			return ""
		}
		fields[i] = value
	}
	return pciComponent(fields[0], fields[1], fields[2], fields[3], fields[4], fields[5])
}

func eventFacts(entries []scopedEvent) []evidence.DiagnosticRow {
	rows := make([]evidence.DiagnosticRow, 0, len(entries))
	var maintenance []evidence.EventRecord
	for _, entry := range entries {
		if entry.category == "planned_transition_requested" {
			maintenance = append(maintenance, entry.event)
		}
	}
	for _, entry := range entries {
		r := entry.event
		row := factRow(r.Identity)
		fact(row, "classification", entry.category)
		fact(row, "channel", r.Channel)
		fact(row, "provider", r.Provider)
		fact(row, "event_id", r.ID)
		fact(row, "record_id", r.RecordID)
		fact(row, "occurred_at", r.Created.Format(time.RFC3339Nano))
		if r.Version != nil {
			fact(row, "event_version", *r.Version)
		}
		if entry.entity != "" {
			fact(row, "related_entity", entry.entity)
		}
		if entry.pciComponent != "" {
			fact(row, "pci_component", entry.pciComponent)
		}
		if entry.label != "" {
			fact(row, "label", entry.label)
		}
		if entry.instance != "" {
			fact(row, "instance_or_revision", entry.instance)
		}
		if entry.category == "unattributed_restart" {
			row.Missing["restart_cause"] = evidence.Unknown
			var nearest evidence.EventRecord
			for _, planned := range maintenance {
				delta := r.Created.Sub(planned.Created)
				if r.Origin == planned.Origin && delta >= 0 && delta <= 15*time.Minute && planned.Created.After(nearest.Created) {
					nearest = planned
				}
			}
			if !nearest.Created.IsZero() {
				fact(row, "nearby_planned_transition_event", nearest.Identity)
			}
		}
		rows = append(rows, row)
	}
	return rows
}

func failureEpisodes(entries []scopedEvent) []evidence.DiagnosticRow {
	type episode struct {
		first, last time.Time
		refs        []string
		incidents   int
	}
	groups := map[string][]episode{}
	seen := map[string]bool{}
	for _, entry := range entries {
		r := entry.event
		if entry.entity == "" || seen[r.Identity] {
			continue
		}
		seen[r.Identity] = true
		version := "unknown"
		if r.Version != nil {
			version = fmt.Sprint(*r.Version)
		}
		key := fmt.Sprintf("%s/%s/%d/%s/%s/%s", r.Channel, r.Provider, r.ID, version, entry.category, entry.entity)
		at := r.Created
		windows := groups[key]
		if len(windows) == 0 || at.Sub(windows[len(windows)-1].first) > 24*time.Hour {
			windows = append(windows, episode{first: at})
		}
		last := &windows[len(windows)-1]
		if last.last.IsZero() || at.Sub(last.last) > time.Minute {
			last.incidents++
		}
		last.last = at
		if len(last.refs) < 6 {
			last.refs = append(last.refs, r.Identity)
		}
		groups[key] = windows
	}
	keys := make([]string, 0, len(groups))
	for key := range groups {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	var rows []evidence.DiagnosticRow
	for _, key := range keys {
		for i, group := range groups[key] {
			if group.incidents < 2 {
				continue
			}
			row := factRow(privateIdentity("episode", fmt.Sprintf("%s/%d", key, i)))
			fact(row, "classification", "repeated_observations")
			fact(row, "confidence_scope", "repetition_within_same_event_schema")
			fact(row, "source_event_category_entity", key)
			fact(row, "distinct_episode_count", group.incidents)
			fact(row, "first_at", group.first.Format(time.RFC3339))
			fact(row, "last_at", group.last.Format(time.RFC3339))
			fact(row, "event_references", group.refs)
			row.Missing["root_cause"] = evidence.Unknown
			rows = append(rows, row)
		}
	}
	return rows
}
