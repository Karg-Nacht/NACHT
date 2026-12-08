// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"time"

	"golang.org/x/sys/windows"
	"nacht/internal/evidence"
	"nacht/internal/intelligence"
	"nacht/internal/processes"
	"nacht/internal/scan"
	"nacht/internal/telemetry"
)

func (a *App) Intelligence() intelligence.Store { return intelligence.Store{State: a.Reports().State} }

func (a *App) Analyze(ctx context.Context, duration time.Duration, learn bool, progress func(scan.Progress)) (intelligence.Report, error) {
	if duration == 0 {
		duration = time.Duration(a.Settings.Scans.Performance.Seconds) * time.Second
	}
	if duration < time.Second || duration > 10*time.Minute {
		return intelligence.Report{}, errors.New("performance duration must be from 1s to 10m")
	}
	checks := []string{"system.events", "processes.resources", "network.endpoints", "performance.observe", "hardware.graphics",
		"storage.device_health", "hardware.devices", "system.failure_episodes", "system.software", "security.protection"}
	if a.Settings.Security.Enabled {
		checks = append(checks, "security.processes", "startup.registry", "startup.tasks", "startup.services")
	}
	work, cancel := context.WithTimeout(ctx, duration+35*time.Second)
	defer cancel()
	boot, _ := processes.BootIdentifier()
	bootStartedNear := time.Now().UTC().Add(-windows.DurationSinceBoot())
	record, scanErr := a.RunScan(work, scan.Request{Profile: scan.Custom, Scope: checks, Input: scan.Input{
		Duration: duration, Extended: true, Analysis: true}}, progress)
	if record.ID == "" {
		return intelligence.Report{}, scanErr
	}
	if after, _ := processes.BootIdentifier(); after != boot {
		boot = ""
		bootStartedNear = time.Time{}
	}
	capture := intelligence.Capture{Learn: learn, BootStartedNear: bootStartedNear,
		Regime: intelligence.BaselineInput{Boot: boot, Regime: "performance/" + duration.String()}}
	for _, check := range record.Checks {
		if check.CheckID == "performance.observe" {
			capturePerformance(check, &capture)
		}
	}
	packageStarted := time.Now()
	capture.Packages, capture.PackageIssue = matchInstalledExecutables(work, a.Registry(), record)
	capture.PackageTime = time.Since(packageStarted)
	report, err := a.Intelligence().Analyze(work, record, capture)
	if record.Status == "FAILED" {
		scanErr = errors.Join(scanErr, errors.New("intelligence source scan failed"))
	}
	return report, errors.Join(scanErr, err)
}

func (a *App) analysisDataset(ctx context.Context, id string) evidence.DiagnosticDataset {
	for _, source := range diagnosticSources {
		if source.id == id {
			start := time.Now().UTC()
			var r scan.Result
			a.collectDiagnostics(ctx, &r, []diagnosticSource{source})
			value := r.Intelligence.Diagnostics[0]
			if value.Observed.Before(start) {
				value.Complete = false
				value.Reason = evidence.Stale
				value.Rows = nil
			}
			return value
		}
	}
	return evidence.DiagnosticDataset{Reason: evidence.Unsupported}
}

func (a *App) analysisHandles(ctx context.Context, boot string) []evidence.HandleObservation {
	if boot == "" {
		return nil
	}
	snapshot := a.waveProcesses(ctx)
	if snapshot == nil {
		return nil
	}
	out := []evidence.HandleObservation{}
	var attempted int
	for _, entry := range snapshot.Rows {
		if ctx.Err() != nil || attempted >= 48 {
			break
		}
		id := entry.Identity
		if id == nil || id.Boot != boot {
			continue
		}
		attempted++
		if row, ok := processes.ObserveHandleCount(ctx, id.PID, id.Created, boot); ok && row.ProcessIdentity == *id {
			out = append(out, row)
		}
	}
	return out
}

func recheckAnalysisHandles(ctx context.Context, before []evidence.HandleObservation, boot string) []evidence.HandleObservation {
	out := []evidence.HandleObservation{}
	for _, entry := range before {
		if ctx.Err() != nil {
			break
		}
		if row, ok := processes.ObserveHandleCount(ctx, entry.PID, entry.Created, boot); ok && row.ProcessIdentity == entry.ProcessIdentity {
			out = append(out, row)
		}
	}
	return out
}

func analysisPower(ds evidence.DiagnosticDataset) (string, string) {
	if ds.Reason == evidence.Stale || len(ds.Rows) != 1 {
		return "", ""
	}
	values := ds.Rows[0].Values
	power, saver := values["ac_line"], values["battery_saver"]
	if (power != "online" && power != "offline") || (saver != "true" && saver != "false") {
		return "", ""
	}
	return power, saver
}

func capturePerformance(check scan.Result, capture *intelligence.Capture) {
	scope := intelligence.Window{Start: check.Started, End: check.Completed}
	private := check.Performance
	metrics := map[string]bool{}
	add := func(m intelligence.Metric) { capture.Metrics = append(capture.Metrics, m); metrics[m.Field] = true }
	at := check.Completed
	if private != nil {
		pStart, sStart := analysisPower(private.PowerBefore)
		pEnd, sEnd := analysisPower(private.PowerAfter)
		if pStart != "" && pStart == pEnd && sStart == sEnd && private.PowerBefore.Observed.Before(private.PowerAfter.Observed) {
			capture.Regime.Power = pEnd
			capture.Regime.Regime += "/saver-" + sEnd
		}
	}
	if data, ok := check.Data.(map[string]any); ok && private != nil {
		points, _ := data["samples"].([]performancePoint)
		cpu := observationWindow(points, scope, "baseline.cpu", func(p performancePoint) telemetry.Number { return p.CPU })
		add(cpu)
		for _, metric := range []struct {
			field, unit string
			read        func(performancePoint) telemetry.Number
		}{
			{"baseline.cpu_frequency", "MHz", func(p performancePoint) telemetry.Number { return p.frequency }},
			{"baseline.cpu_temperature", "°C", func(p performancePoint) telemetry.Number { return p.temperature }},
		} {
			reading := observationWindow(points, scope, metric.field, metric.read, metric.unit)
			if cpu.Reason.Valid() {
				reading.Reason = evidence.WindowInsufficient
			} else {
				reading.Scope = "cpu-busy-band-" + strconv.Itoa(min(4, int(cpu.Value/20)))
			}
			if !reading.Reason.Valid() {
				add(reading)
			}
		}
		add(observationWindow(points, scope, "baseline.memory", func(p performancePoint) telemetry.Number { return p.Memory.Usage }))
		first, _ := data["disk_start"].([]diskCounters)
		last, _ := data["disk_end"].([]diskCounters)
		i, ok1 := diskTotal(first)
		j, ok2 := diskTotal(last)
		if ok1 && ok2 && !private.DiskBefore.IsZero() && private.DiskAfter.After(private.DiskBefore) {
			win := intelligence.Window{Start: private.DiskBefore, End: private.DiskAfter}
			add(intelligence.Metric{Field: "baseline.disk_read", Provider: "wmi-physicaldisk-formatted", Unit: "bytes/s",
				At: win.End, Window: win, Value: float64(i.DiskReadBytesPersec)/2 + float64(j.DiskReadBytesPersec)/2})
			add(intelligence.Metric{Field: "baseline.disk_write", Provider: "wmi-physicaldisk-formatted", Unit: "bytes/s",
				At: win.End, Window: win, Value: float64(i.DiskWriteBytesPersec)/2 + float64(j.DiskWriteBytesPersec)/2})
		}
		d := private.Commit
		if d.Provider == "PV09" && len(d.Rows) == 1 && d.Reason != evidence.Stale {
			row := d.Rows[0]
			total, e1 := strconv.ParseUint(row.Values["commit_total_bytes"], 10, 64)
			limit, e2 := strconv.ParseUint(row.Values["commit_limit_bytes"], 10, 64)
			if e1 == nil && e2 == nil && limit > 0 && total <= limit {
				add(intelligence.Metric{Field: "baseline.commit", Provider: "PV09", Unit: "%", At: d.Observed,
					Window: intelligence.Window{Start: d.Observed, End: d.Observed}, Value: 100 * float64(total) / float64(limit)})
			}
		}
		before := map[string]evidence.HandleObservation{}
		for _, row := range private.HandlesBefore {
			before[row.ID] = row
		}
		for _, row := range private.HandlesAfter {
			first, ok := before[row.ID]
			if !ok || first.ProcessIdentity != row.ProcessIdentity || !first.At.Before(row.At) {
				continue
			}
			id := row.ProcessIdentity
			add(intelligence.Metric{Field: "baseline.handles", Provider: "win32-process-handle-count", Unit: "count", At: row.At,
				Window: intelligence.Window{Start: first.At, End: row.At}, Value: float64(row.Count), Process: &id})
		}
	} else if points, ok := check.Data.([]performancePoint); ok {
		cpu := observationWindow(points, scope, "baseline.cpu", func(p performancePoint) telemetry.Number { return p.CPU })
		add(cpu)
		for _, metric := range []struct {
			field, unit string
			read        func(performancePoint) telemetry.Number
		}{
			{"baseline.cpu_frequency", "MHz", func(p performancePoint) telemetry.Number { return p.frequency }},
			{"baseline.cpu_temperature", "°C", func(p performancePoint) telemetry.Number { return p.temperature }},
		} {
			reading := observationWindow(points, scope, metric.field, metric.read, metric.unit)
			if cpu.Reason.Valid() {
				reading.Reason = evidence.WindowInsufficient
			} else {
				reading.Scope = "cpu-busy-band-" + strconv.Itoa(min(4, int(cpu.Value/20)))
			}
			if !reading.Reason.Valid() {
				add(reading)
			}
		}
		add(observationWindow(points, scope, "baseline.memory", func(p performancePoint) telemetry.Number { return p.Memory.Usage }))
	}
	for _, spec := range []struct{ field, source, unit string }{
		{"baseline.cpu", "cpu", "%"}, {"baseline.memory", "memory", "%"}, {"baseline.commit", "PV09", "%"},
		{"baseline.disk_read", "wmi-physicaldisk-formatted", "bytes/s"}, {"baseline.disk_write", "wmi-physicaldisk-formatted", "bytes/s"},
		{"baseline.handles", "win32-process-handle-count", "count"},
	} {
		if metrics[spec.field] {
			continue
		}
		reason := check.Missing
		if !reason.Valid() {
			reason = evidence.WindowInsufficient
		}
		add(intelligence.Metric{Field: spec.field, Provider: spec.source, Unit: spec.unit, At: at, Window: scope, Reason: reason})
	}
}

func diskTotal(sets []diskCounters) (diskCounters, bool) {
	var out diskCounters
	for _, row := range sets {
		if row.Name != "_Total" {
			continue
		}
		if out.Name != "" {
			return diskCounters{}, false
		}
		out = row
	}
	return out, out.Name != ""
}

func observationWindow(points []performancePoint, scope intelligence.Window, field string, read func(performancePoint) telemetry.Number, unit ...string) intelligence.Metric {
	m := intelligence.Metric{Field: field, Provider: "performance.observe", Unit: "%", At: scope.End, Window: scope, Reason: evidence.WindowInsufficient}
	if len(unit) > 0 {
		m.Unit = unit[0]
	}
	var values []float64
	var first, last time.Time
	for _, p := range points {
		n := read(p)
		if n.Status != telemetry.Available || n.Value == nil || n.Unit != m.Unit ||
			n.CollectedAt.Before(scope.Start) || n.CollectedAt.After(scope.End) || !n.CollectedAt.After(last) {
			continue
		}
		if first.IsZero() {
			first = n.CollectedAt
			m.Provider = n.Source
		}
		if m.Provider != n.Source {
			m.Reason = evidence.Partial
			return m
		}
		last = n.CollectedAt
		values = append(values, *n.Value)
	}
	if len(values) < 2 || m.Provider == "" {
		m.Provider = "performance.observe"
		return m
	}
	slices.Sort(values)
	value := values[len(values)/2]
	if len(values)%2 == 0 {
		value = value/2 + values[len(values)/2-1]/2
	}
	m.At, m.Window, m.Value, m.Reason = last, intelligence.Window{Start: first, End: last}, value, ""
	return m
}
