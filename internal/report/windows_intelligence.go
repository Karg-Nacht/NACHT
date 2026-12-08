// SPDX-License-Identifier: GPL-3.0-only

package report

import (
	"slices"
	"time"

	"nacht/internal/evidence"
)

func validWindowsIntelligence(v *evidence.WindowsIntelligence) bool {
	if v == nil {
		return true
	}
	if v.Version != evidence.WindowsIntelligenceVersion ||
		v.Events == nil && v.Processes == nil && v.Network == nil && len(v.Diagnostics) == 0 {
		return false
	}
	if !validDiagnostics(v.Diagnostics) {
		return false
	}
	events := map[string]bool{}
	if v.Events != nil {
		b := v.Events
		channels := [...]string{"System", "Application", "Security"}
		limits := map[string]int{"quick": 48, "standard": 128, "extended": 192}
		limit := limits[b.Window.Profile]
		if b.Version != 1 || limit == 0 || b.Window.Start.IsZero() || !b.Window.End.After(b.Window.Start) ||
			b.Window.End.Sub(b.Window.Start) > 7*24*time.Hour || len(b.Channels) != len(channels) ||
			b.DiscoveredTotal < 0 || b.UnsupportedDiscovered < 0 || b.UnsupportedDiscovered > b.DiscoveredTotal ||
			len(b.Records) > 3*limit || b.Source != "windows-event-log" || b.Window.Scope != "local-channels-v1" {
			return false
		}
		counts := map[string]int{}
		for _, event := range b.Records {
			if event.Identity != event.Key() || events[event.Identity] || !slices.Contains(channels[:], event.Channel) ||
				event.RecordID == 0 || event.Created.IsZero() || len(event.Provider) > 256 || len(event.Data) > 1 || event.UninterpretedFields < 0 {
				return false
			}
			for key := range event.Data {
				if !(event.Interpretation == "process_created" && key == "NewProcessId" ||
					event.Interpretation == "unclean_restart_reported" && key == "BugcheckCode") {
					return false
				}
			}
			counts[event.Channel]++
			events[event.Identity] = true
		}
		for i, channel := range b.Channels {
			if channels[i] != channel.Channel || channel.Limit != limit || channel.Count != counts[channel.Channel] ||
				channel.Count < 0 || channel.Malformed < 0 || channel.Count+channel.Malformed > limit ||
				!validCode(channel.Native) || channel.Reason != "" && !channel.Reason.Valid() {
				return false
			}
		}
	}
	processes := map[string]bool{}
	if p := v.Processes; p != nil {
		if p.Source != "win32-process-instance" || len(p.Rows) > 1024 || p.Start.IsZero() || p.End.Before(p.Start) && p.Reason != evidence.WindowInsufficient {
			return false
		}
		for _, row := range p.Rows {
			if !validCode(row.Native) || !validIdentity(row.Identity, row.PID) || row.Observed.IsZero() ||
				row.Identity == nil && !row.Reason.Valid() || row.Identity != nil && row.Reason != "" {
				return false
			}
			if row.Identity != nil {
				processes[row.Identity.ID] = true
			}
		}
	}
	if net := v.Network; net != nil {
		if net.Source != "ip-helper-attributed" || len(net.Rows) > 4096 {
			return false
		}
		for i, row := range net.Rows {
			if row.Row != i || row.Protocol != "tcp" && row.Protocol != "udp" ||
				row.Family != 2 && row.Family != 23 || row.Start.IsZero() || row.End.Before(row.Start) && row.Reason != evidence.WindowInsufficient ||
				!validIdentity(row.Process, row.PID) {
				return false
			}
			switch row.Status {
			case evidence.Linked:
				if row.Reason != "" || row.Process == nil || row.Before == nil || row.After == nil ||
					row.BoundAt == nil || row.BoundAt.Before(row.Process.Created) || row.BoundAt.After(row.End) ||
					row.Before.After(row.Start) || row.After.Before(row.End) {
					return false
				}
			case evidence.Unresolved, evidence.Ambiguous:
				if row.Process != nil || !row.Reason.Valid() {
					return false
				}
			default:
				return false
			}
		}
	}
	if len(v.Relationships) > len(events) {
		return false
	}
	links := map[string]bool{}
	for _, link := range v.Relationships {
		if !events[link.Event] || links[link.Event] || link.Type != "process_creation" ||
			link.Process != "" && !processes[link.Process] || len(link.Candidates) > len(processes) {
			return false
		}
		for _, candidate := range link.Candidates {
			if !processes[candidate] {
				return false
			}
		}
		links[link.Event] = true
	}
	return true
}

func validDiagnostics(datasets []evidence.DiagnosticDataset) bool {
	if len(datasets) > 40 {
		return false
	}
	for _, data := range datasets {
		if !evidenceKey.MatchString(data.Check) || !evidenceKey.MatchString(data.Provider) ||
			len(data.Scope) == 0 || len(data.Scope) > 120 || data.Observed.IsZero() ||
			data.Complete != (data.Reason == "") || !data.Complete && !data.Reason.Valid() ||
			!validCode(data.Native) || len(data.Rows) > evidence.DiagnosticRowLimit {
			return false
		}
		for _, row := range data.Rows {
			if row.Entity == "" || len(row.Entity) > 160 || !validCode(row.Native) ||
				row.Reason != "" && !row.Reason.Valid() || len(row.Values)+len(row.Missing) > 40 {
				return false
			}
			for field, value := range row.Values {
				if !evidenceKey.MatchString(field) || len(value) > 512 || row.Missing[field] != "" {
					return false
				}
			}
			for field, reason := range row.Missing {
				if !evidenceKey.MatchString(field) || !reason.Valid() {
					return false
				}
			}
		}
	}
	return true
}

func validIdentity(id *evidence.ProcessIdentity, pid uint32) bool {
	return id == nil || id.ID != "" && id.PID == pid && len(id.Boot) == 38 &&
		id.ID == evidence.NewProcessIdentity(pid, id.Created, id.Boot).ID
}
