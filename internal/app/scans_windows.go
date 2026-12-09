// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"nacht/internal/control"
	"nacht/internal/core"
	"nacht/internal/evidence"
	"nacht/internal/processes"
	"nacht/internal/report"
	"nacht/internal/scan"
	"nacht/internal/security"
	"nacht/internal/telemetry"
)

func (a *App) Scans() (*scan.Engine, error) {
	a.scanOnce.Do(func() {
		settings := a.Settings.Scans
		timeout := time.Duration(settings.Timeouts.Default) * time.Second
		newCheck := func(id, name, description, group string, profiles []scan.Profile, run func(context.Context, scan.Input) scan.Result, capabilities ...string) scan.Check {
			return scan.Check{ID: id, Name: name, Description: description, Category: group, Profiles: profiles,
				Capabilities: capabilities, Platform: "windows", Timeout: timeout, Cost: "low", ReadOnly: true, Run: run}
		}
		quickFull := []scan.Profile{scan.Quick, scan.Full}
		full := []scan.Profile{scan.Full}
		security := []scan.Profile{scan.Security}
		startup := []scan.Profile{scan.Full, scan.Startup, scan.Security}
		checks := []scan.Check{
			newCheck("system.host", "Windows and host", "Windows edition, architecture, build and uptime", "system", quickFull, a.scanHost, "system.identity"),
			newCheck("hardware.telemetry", "Hardware and telemetry", "CPU, memory, GPUs and sensors reported by providers", "hardware", quickFull, a.scanHardware, "cpu.utilization", "memory.total", "gpu.identification"),
			newCheck("storage.volumes", "Mounted storage", "Volume capacity and low space warnings", "storage", []scan.Profile{scan.Quick, scan.Full, scan.Performance}, a.scanStorage, "storage.volumes"),
			newCheck("system.providers", "Provider health", "Discovery, availability, recent collection failures and fallbacks", "providers", []scan.Profile{scan.Quick, scan.Full, scan.Performance}, a.scanProviders),
			newCheck("system.environment", "Environment and PATH", "Windows directories, effective PATH and names of environment variables", "system", full, scanEnvironment),
			newCheck("system.software", "Installed applications", "Visible application registrations in Windows uninstall keys", "system", full, scanSoftware),
			newCheck("hardware.devices", "Device inventory", "Plug and Play device identifiers, classes and status", "hardware", full, a.scanDevices),
			newCheck("hardware.drivers", "Device driver inventory", "Plug and Play driver publisher, version and device associations", "hardware", []scan.Profile{scan.Full, scan.Security}, a.scanDeviceDrivers),
			newCheck("system.events", "Windows event errors", "Recent application and system event errors with message text omitted", "system", full, a.scanEvents),
			newCheck("processes.resources", "Process resources", "Top CPU and RAM consumers", "processes", []scan.Profile{scan.Full}, a.scanProcesses, "process.list"),
			newCheck("performance.observe", "Resource observation", "Sample CPU, memory, GPU, disk and process activity over time", "performance", []scan.Profile{scan.Performance}, a.scanPerformance, "cpu.utilization", "process.list"),
			newCheck("network.adapters", "Network adapters", "Passive inventory of addresses, DNS, gateway, routes and interface counters", "network", []scan.Profile{scan.Full, scan.Network}, scanAdapters, "network.interfaces"),
			newCheck("network.endpoints", "TCP and UDP endpoints", "Local endpoints with owning process identifiers", "network", []scan.Profile{scan.Full, scan.Network, scan.Security}, a.scanEndpoints),
			newCheck("startup.registry", "Startup folders and Run keys", "Current user and machine startup folders, Run and RunOnce registrations", "startup", startup, a.scanStartupEntries),
			newCheck("startup.services", "Services and drivers", "Service and driver configuration, state and executable metadata", "startup", startup, a.scanServices),
			newCheck("startup.tasks", "Scheduled tasks", "Registered tasks, execution principal, trigger types and executable actions", "startup", startup, a.scanTasks),
			newCheck("startup.wmi", "WMI event subscriptions", "Permanent filter-to-consumer bindings when visible", "startup", startup, a.scanWMI),
			newCheck("security.processes", "Running executable metadata", "Running process metadata, local signature verification and relevant hashes", "security", security, a.scanSecurityProcesses),
			newCheck("security.policy", "Local security policy", "Relevant protection settings from the registry", "security", []scan.Profile{scan.Full, scan.Security}, a.scanSecurityPolicy),
			newCheck("integrity.filesystem", "Filesystem status", "Read the dirty bit of local fixed volumes", "integrity", full, a.scanFilesystem),
			newCheck("integrity.component", "Component store CheckHealth", "Read DISM component store health flags", "integrity", nil, integrityCommand("dism-check")),
			newCheck("integrity.deep", "Component store ScanHealth", "Run DISM component store verification", "integrity", nil, integrityCommand("dism-scan")),
			newCheck("integrity.sfc", "Protected system files", "Verify system files with SFC verify-only mode", "integrity", nil, integrityCommand("sfc")),
		}
		for i := range checks {
			switch checks[i].ID {
			case "performance.observe":
				checks[i].Cost = "moderate"
				checks[i].Timeout = 620 * time.Second
			case "integrity.deep", "integrity.sfc":
				checks[i].Category = "integrity-optional"
				checks[i].Cost = "high"
				checks[i].Timeout = time.Duration(settings.Timeouts.Full) * time.Second
			case "integrity.component":
				checks[i].Category = "integrity-optional"
				checks[i].Timeout = time.Duration(settings.Timeouts.Full) * time.Second
			case "security.processes", "startup.services", "startup.tasks", "startup.registry":
				checks[i].Cost = "moderate"
				checks[i].Timeout = time.Duration(settings.Timeouts.Security) * time.Second
			}
		}
		for i := range checks {
			switch checks[i].ID {
			case "system.providers":
				for _, id := range a.Registry().CapabilityIDs() {
					if !waveCapability(id) {
						checks[i].Fields = append(checks[i].Fields, evidence.Field{ID: id, Scope: "registry"})
					}
				}
				if a.nativeDiscovery {
					checks[i].Fields = append(checks[i].Fields, evidence.Field{ID: "process.executable_path_presence", Scope: "current-process"})
				}
			case "system.events":
				checks[i].Fields = append(checks[i].Fields, eventCoverageFields()...)
			case "processes.resources":
				checks[i].Fields = append(checks[i].Fields, processCoverageField)
			case "network.endpoints":
				for _, family := range endpointFamilies {
					checks[i].Fields = append(checks[i].Fields, evidence.Field{ID: "endpoint_rows", Scope: family.scope}, evidence.Field{ID: "endpoint_attribution", Scope: family.scope})
				}
			}
		}
		checks = a.attachDiagnosticChecks(checks)
		a.scanEngine, a.scanError = scan.New(a.Version, settings.Concurrency, checks)
	})
	return a.scanEngine, a.scanError
}

func (a *App) Reports() report.Store {
	return report.Store{State: a.Paths.State, Limit: a.Settings.Scans.HistoryLimit}
}

func (a *App) ScanAndStore(ctx context.Context, req scan.Request, progress func(scan.Progress)) (scan.Record, error) {
	record, scanErr := a.RunScan(ctx, req, progress)
	if record.ID == "" {
		return record, scanErr
	}
	record, err := report.Clean(record, a.Settings.Reports.Redact)
	if err != nil {
		return record, errors.Join(scanErr, err)
	}
	if progress != nil {
		progress(scan.Progress{Profile: req.Profile, Phase: "REPORTING", Completed: len(record.Checks),
			Total: len(record.Checks), Elapsed: time.Since(record.Started)})
	}
	saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	record, err = a.Reports().Save(saveCtx, record)
	return record, errors.Join(scanErr, err)
}

func (a *App) RunScan(ctx context.Context, req scan.Request, progress func(scan.Progress)) (scan.Record, error) {
	engine, err := a.Scans()
	if err != nil {
		return scan.Record{}, err
	}
	if req.Input.Extended {
		if req.Input.EventWindow == "" {
			req.Input.EventWindow = "standard"
			switch req.Profile {
			case scan.Quick:
				req.Input.EventWindow = "quick"
			case scan.Full:
				req.Input.EventWindow = "extended"
			}
		}
		if _, ok := eventProfileByName(req.Input.EventWindow); !ok {
			return scan.Record{}, errors.New("unknown event window")
		}
		if err := a.registerWaveProviders(); err != nil {
			return scan.Record{}, err
		}
	}
	if req.Profile == scan.Security && !a.Settings.Security.Enabled {
		return scan.Record{}, errors.New("security review is disabled in configuration")
	}
	if req.Input.Duration == 0 {
		req.Input.Duration = time.Duration(a.Settings.Scans.Performance.Seconds) * time.Second
	}
	if req.Input.Duration < time.Second || req.Input.Duration > 10*time.Minute {
		return scan.Record{}, errors.New("performance duration must be from 1s to 10m")
	}
	var budget time.Duration
	switch req.Profile {
	case scan.Full:
		budget = time.Duration(a.Settings.Scans.Timeouts.Full) * time.Second
	case scan.Security:
		budget = time.Duration(a.Settings.Scans.Timeouts.Security) * time.Second
	default:
		if req.Input.Extended {
			budget = a.extendedBudget(engine, req)
		}
	}
	if budget > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, budget)
		defer cancel()
	}
	ctx = context.WithValue(ctx, fileInspectionCacheKey{}, &security.FileCache{})
	if req.Input.Analysis {
		ctx = context.WithValue(ctx, strictInspectionKey{}, true)
	}
	return engine.Run(ctx, req, progress)
}

func (a *App) extendedBudget(engine *scan.Engine, req scan.Request) time.Duration {
	base := time.Duration(a.Settings.Scans.Timeouts.Default) * time.Second
	if req.Profile != scan.Custom && req.Profile != scan.Performance && len(req.Include) == 0 {
		return base
	}
	checks, err := engine.Scope(req)
	if err != nil {
		return 0
	}
	var total time.Duration
	for _, c := range checks {
		if c.ID == "performance.observe" {
			total += req.Input.Duration + 20*time.Second
		} else {
			total += c.Timeout
		}
	}
	return max(base, total)
}

func inventory(data any, summary string, err error) scan.Result {
	if err == nil {
		return scan.Result{Status: scan.Info, Summary: summary, Data: data}
	}
	status := scan.Error
	if errors.Is(err, control.ErrPermission) || errors.Is(err, control.ErrUnsupported) {
		status = scan.Unavailable
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, evidence.Timeout) {
		status = scan.Timeout
	}
	if errors.Is(err, context.Canceled) {
		status = scan.Skipped
	}
	return scan.Result{Status: status, Summary: summary, Data: data, Error: err.Error(),
		Missing: windowsMissing(err), Native: windowsErrorCode(err)}
}

func (a *App) scanHost(ctx context.Context, _ scan.Input) scan.Result {
	r := a.Registry()
	r.Poll(ctx, []string{hostProvider}, false, false, true)
	data, err := r.Data(hostProvider)
	h, present := data.(telemetry.Host)
	h.User = ""
	if !present {
		if ctx.Err() != nil {
			return inventory(nil, "Windows host identity and uptime", ctx.Err())
		}
		if err == nil {
			return scan.Result{Status: scan.Unavailable, Missing: evidence.Unknown, Summary: "No host identity sample was returned"}
		}
		return inventory(nil, "Windows host identity unavailable", err)
	}
	return inventory(h, "Windows host identity and uptime", err)
}

func (a *App) scanHardware(ctx context.Context, _ scan.Input) scan.Result {
	r := a.Registry()
	ids := append([]string{cpuProvider, memoryProvider, graphicsProvider}, a.gpuIDs...)
	ids = append(ids, a.tempIDs...)
	ids = append(ids, a.fanIDs...)
	r.Poll(ctx, ids, false, false, true)
	s := a.makeSnapshot()
	res := inventory(map[string]any{"cpu": s.CPU, "memory": s.Memory, "gpus": s.GPUs, "sensors": s.Sensors},
		fmt.Sprintf("%d CPU threads · %d display adapters · %d sensor readings", s.CPU.Logical, len(s.GPUs), len(s.Sensors)), nil)
	for _, k := range []string{"cpu", "memory", "gpu", "temperatures", "fans"} {
		if issue := s.Issues[k]; issue != "" {
			res.Evidence = append(res.Evidence, scan.Evidence{Source: k, Value: issue})
		}
	}
	if s.CPU.Usage.Value == nil || s.Memory.Total.Value == nil || len(res.Evidence) != 0 {
		res.Status = scan.Unavailable
		if s.CPU.Usage.Value != nil || s.Memory.Total.Value != nil || len(s.GPUs) != 0 {
			res.Missing = evidence.Partial
		}
	}
	return res
}

func (a *App) scanStorage(ctx context.Context, _ scan.Input) scan.Result {
	volumes, err := a.Volumes(ctx)
	res := inventory(volumes[:min(len(volumes), 256)], fmt.Sprintf("%d mounted volumes", len(volumes)), err)
	usable := 0
	for _, v := range volumes[:min(len(volumes), 256)] {
		if v.Available.Value == nil || v.Total.Value == nil || *v.Total.Value == 0 {
			continue
		}
		usable++
		free := 100 * float64(*v.Available.Value) / float64(*v.Total.Value)
		if free < a.Settings.Diagnostics.LowDiskWarningPercent {
			if err == nil {
				res.Status = scan.Warning
			}
			res.Evidence = append(res.Evidence, scan.Evidence{Source: "storage.volumes", Object: v.Mount, Value: fmt.Sprintf("%.1f%% available", free)})
			res.Recommendation = "Review capacity on the listed volumes."
		}
	}
	if usable == 0 && err == nil {
		res.Status = scan.Unavailable
		res.Summary = "No volume capacity readings available"
	}
	if usable > 0 && usable < len(volumes) && err == nil {
		res.Missing = evidence.Partial
	}
	return res
}

func (a *App) scanProviders(ctx context.Context, input scan.Input) scan.Result {
	caps := slices.DeleteFunc(a.Discover(ctx, false), func(c core.Assessment) bool { return waveCapability(c.ID) })
	providers := slices.DeleteFunc(a.Registry().Providers(), func(p core.Health) bool { return waveProvider(p.ID) })
	res := inventory(map[string]any{"capabilities": caps, "providers": providers}, fmt.Sprintf("%d capabilities and %d providers", len(caps), len(providers)), ctx.Err())
	if input.Extended {
		res.Observations, res.Attempts = a.Registry().EvidenceForDiscovery()
		res.Observations = slices.DeleteFunc(res.Observations, func(o evidence.Observation) bool { return waveCapability(o.Field.ID) })
		res.Attempts = slices.DeleteFunc(res.Attempts, func(a evidence.Attempt) bool { return waveProvider(a.Provider) })
	}
	for _, c := range caps {
		if c.Status == core.Unavailable || c.Status == core.Restricted || c.Status == core.Stale {
			res.Evidence = append(res.Evidence, scan.Evidence{Source: "capability registry", Object: c.ID, Value: string(c.Status)})
		}
	}
	if res.Status == scan.Info && len(res.Evidence) != 0 {
		res.Status = scan.Warning
	}
	return res
}

func topProcesses(values []processes.Entry) map[string][]processes.Entry {
	clean := slices.Clone(values)
	for i := range clean {
		clean[i].Owner = ""
	}
	top := map[string][]processes.Entry{}
	for _, order := range []processes.Sort{processes.ByCPU, processes.ByMemory} {
		list := processes.Filter(clean, "", order, false)
		top[string(order)] = list[:min(len(list), 20)]
	}
	return top
}

func (a *App) scanProcesses(ctx context.Context, input scan.Input) scan.Result {
	values, err := a.Processes(ctx, true)
	result := inventory(topProcesses(values), fmt.Sprintf("%d visible processes", len(values)), err)
	if input.Extended {
		snapshot := a.waveProcesses(ctx)
		if snapshot != nil {
			result.Intelligence = &evidence.WindowsIntelligence{Processes: snapshot}
			result.Observations = []evidence.Observation{processCoverage(*snapshot)}
		}
		result.Attempts = waveAttempts(a.Registry(), processes.ProcessIdentitySource)
	}
	return result
}

type performancePoint struct {
	At                     time.Time        `json:"observed_at"`
	CPU                    telemetry.Number `json:"cpu"`
	Memory                 telemetry.Memory `json:"memory"`
	GPU                    []telemetry.GPU  `json:"gpus"`
	frequency, temperature telemetry.Number
}

func (a *App) scanPerformance(ctx context.Context, input scan.Input) scan.Result {
	ticker := time.NewTicker(max(time.Second, input.Duration/120))
	defer ticker.Stop()
	timer := time.NewTimer(input.Duration)
	defer timer.Stop()
	var points []performancePoint
	var private *evidence.PerformanceContext
	var boot string
	if input.Analysis {
		private = &evidence.PerformanceContext{}
		boot, _ = processes.BootIdentifier()
		private.PowerBefore = a.analysisDataset(ctx, "PV19")
		private.HandlesBefore = a.analysisHandles(ctx, boot)
	}
	firstDisk, firstErr := a.collectDiskCounters(ctx)
	first, firstProcessErr := a.Processes(ctx, true)
	if private != nil {
		private.DiskBefore = time.Now().UTC()
		timer.Reset(input.Duration)
	}
	observe := func() {
		s := a.Snapshot(ctx)
		point := performancePoint{At: s.CollectedAt, CPU: s.CPU.Usage, Memory: s.Memory, GPU: s.GPUs}
		if input.Analysis {
			point.frequency, point.temperature = s.CPU.Current, telemetry.CPUTemperature(s.Sensors)
		}
		points = append(points, point)
		checkpoint := inventory(slices.Clone(points), fmt.Sprintf("%d samples preserved", len(points)), nil)
		if private != nil {
			snapshot := *private
			checkpoint.Performance = &snapshot
		}
		scan.Publish(ctx, checkpoint)
	}
	observe()
	for {
		select {
		case <-ctx.Done():
			r := inventory(points, fmt.Sprintf("%d samples preserved", len(points)), ctx.Err())
			r.Performance = private
			return r
		case <-ticker.C:
			observe()
		case <-timer.C:
			observe()
			lastDisk, lastErr := a.collectDiskCounters(ctx)
			diskAfter := time.Now().UTC()
			entries, err := a.Processes(ctx, false)
			if private != nil {
				private.DiskAfter = diskAfter
				private.HandlesAfter = recheckAnalysisHandles(ctx, private.HandlesBefore, boot)
				private.Commit = a.analysisDataset(ctx, "PV09")
				private.PowerAfter = a.analysisDataset(ctx, "PV19")
			}
			data := map[string]any{"samples": points, "top_processes": topProcesses(entries), "disk_start": firstDisk, "disk_end": lastDisk,
				"sustained_processes": sustainedProcesses(first, entries, a.Settings.Diagnostics.HighCPUPercent)}
			err = errors.Join(firstProcessErr, err)
			r := inventory(data, fmt.Sprintf("%d CPU, memory and GPU samples", len(points)), err)
			r.Performance = private
			if private != nil && (firstErr != nil || lastErr != nil) {
				private.DiskBefore, private.DiskAfter = time.Time{}, time.Time{}
			}
			if ioErr := errors.Join(firstErr, lastErr); ioErr != nil {
				r.Evidence = append(r.Evidence, scan.Evidence{Source: "disk counters", Value: ioErr.Error()})
				if r.Status == scan.Info {
					r.Status = scan.Unavailable
				}
			}
			for _, finding := range a.resourceFindings() {
				r.Evidence = append(r.Evidence, scan.Evidence{Source: "resource thresholds", Object: finding.Name, Value: finding.Evidence})
				if r.Status == scan.Info {
					r.Status = scan.Warning
				}
			}
			return r
		}
	}
}

func sustainedProcesses(first, latest []processes.Entry, threshold float64) []processes.Entry {
	candidates := make(map[int32]time.Time)
	for _, entry := range first {
		if entry.Started != nil && entry.CPU.Value != nil && *entry.CPU.Value >= threshold {
			candidates[entry.PID] = *entry.Started
		}
	}
	var result []processes.Entry
	for _, entry := range latest {
		start, ok := candidates[entry.PID]
		if ok && entry.Started != nil && entry.Started.Equal(start) && entry.CPU.Value != nil && *entry.CPU.Value >= threshold {
			entry.Owner = ""
			result = append(result, entry)
		}
	}
	result = processes.Filter(result, "", processes.ByCPU, false)
	return result[:min(len(result), 20)]
}
