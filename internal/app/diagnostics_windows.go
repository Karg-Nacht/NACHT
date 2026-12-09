// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"nacht/internal/core"
	"nacht/internal/evidence"
	"nacht/internal/scan"
	"nacht/internal/security"
)

type diagnosticSource struct {
	id, capability, check, scope string
	budget                       time.Duration
	read                         func(context.Context, *App) ([]evidence.DiagnosticRow, error)
}

type diagnosticCheck struct {
	id, name, description, category string
	profiles                        []scan.Profile
}

var diagnosticChecks = []diagnosticCheck{
	{"security.protection", "Antivirus and firewall posture", "WSC aggregate and registered products, Defender mode and independent firewall profiles", "security", []scan.Profile{scan.Full, scan.Security}},
	{"security.platform", "Platform protection", "Secure Boot, TPM and BitLocker observations", "security", []scan.Profile{scan.Full, scan.Security}},
	{"system.power", "Power and battery", "AC/DC status and individual battery capacities", "hardware", []scan.Profile{scan.Full, scan.Performance}},
	{"storage.device_health", "Storage identity and health", "Volume extents, physical devices, filesystem flags and NVMe health", "storage", []scan.Profile{scan.Full}},
	{"storage.spaces", "Storage Spaces topology", "Per-pool, virtual and physical storage relationships", "storage", []scan.Profile{scan.Full}},
	{"system.update_history", "Windows Update history", "Local update history and historical servicing events", "system", []scan.Profile{scan.Full}},
	{"system.failure_episodes", "Recurring Windows failures", "Bounded WER, WHEA, display recovery and restart evidence", "system", []scan.Profile{scan.Full}},
	{"hardware.graphics", "Windows graphics engines", "DXGI adapters and sampled WDDM engines", "hardware", []scan.Profile{scan.Full, scan.Performance}},
}

var diagnosticSources = []diagnosticSource{
	{"PV21-msi", "msi", "system.software", "machine and selected current user MSI contexts", 2 * time.Second, collectMSI},
	{"PV21-msix", "msix", "system.software", "WinRT MSIX packages for the current identity", 2 * time.Second, collectMSIX},
	{"PV23-wsc", "wsc", "security.protection", "Security Center aggregate and registered antivirus products", 1500 * time.Millisecond, collectWSC},
	{"PV23-defender", "defender", "security.protection", "Defender WMI status under the current token", 1500 * time.Millisecond, collectDefender},
	{"PV23-firewall", "firewall", "security.protection", "domain, private and public firewall profiles", 1500 * time.Millisecond, collectFirewall},
	{"PV24", "platform_protection", "security.platform", "firmware boot state and TPM device information", 500 * time.Millisecond, collectPlatformProtection},
	{"PV24-fve", "bitlocker", "security.platform", "FVE protection, lock and conversion states", 2 * time.Second, collectBitLocker},
	{"PV19", "system_power", "system.power", "aggregate local power manager status", 300 * time.Millisecond, collectSystemPower},
	{"PV19-battery", "battery_devices", "system.power", "present battery device interfaces", time.Second, collectBatteries},
	{"PV05-tasks", "task_history", "startup.tasks", "Task Scheduler Operational and Security events in the last seven days", 3 * time.Second, collectTaskHistory},
	{"PV17", "storage_properties", "storage.device_health", "local volume extents, NTFS dirty flags and disk interfaces", 6 * time.Second, collectStorage},
	{"PV25", "storage_spaces", "storage.spaces", "Storage management namespace and concrete storage pools", 4 * time.Second, collectStorageSpaces},
	{"PV11", "wua_history", "system.update_history", "Windows Update Agent local history within thirty days", 2 * time.Second, collectUpdateHistory},
	{"PV05-servicing", "servicing_events", "system.update_history", "System and Setup servicing history for seven days", 3 * time.Second, collectServicingHistory},
	{"PV05-failures", "failure_events", "system.failure_episodes", "System and Application failure events for seven days", 3 * time.Second, collectFailureHistory},
	{"PV02", "scm", "startup.services", "services visible to the current token", time.Second, collectSCMDiagnostics},
	{"PV03", "task_scheduler", "startup.tasks", "local Task Scheduler folders", 2 * time.Second, collectTaskDiagnostics},
	{"PV09", "memory_commit", "hardware.telemetry", "system commit and cache", 200 * time.Millisecond, collectCommit},
	{"PV12", "cpu_topology", "hardware.telemetry", "logical processor groups and relationships", 500 * time.Millisecond, collectTopology},
	{"PV13", "smbios", "hardware.telemetry", "firmware memory devices", time.Second, collectSMBIOS},
	{"PV14", "dxgi", "hardware.graphics", "local DXGI adapters", time.Second, collectDXGI},
	{"PV07", "wddm", "hardware.graphics", "local WDDM process-engine instances", time.Second, collectWDDM},
	{"PV15-nvml", "nvml", "hardware.graphics", "optional NVIDIA NVML per-device sensor queries", 1500 * time.Millisecond, collectNVML},
	{"PV10", "pnp", "hardware.devices", "installed and present local device nodes", 1500 * time.Millisecond, collectPnP},
}

func (s diagnosticSource) capabilityID() string { return "diagnostic." + s.capability }

type diagnosticCheckpointKey struct{}
type diagnosticPrivateKey struct{}

type taskDiagnosticPayload struct {
	data    evidence.DiagnosticDataset
	actions []security.Object
}

func taskActions(ctx context.Context, values []security.Object) {
	if receive, ok := ctx.Value(diagnosticPrivateKey{}).(func([]security.Object)); ok {
		receive(values)
	}
}

func publishDiagnostic(ctx context.Context, rows []evidence.DiagnosticRow) {
	if checkpoint, ok := ctx.Value(diagnosticCheckpointKey{}).(func([]evidence.DiagnosticRow)); ok {
		checkpoint(rows)
	}
}

func (s diagnosticSource) observation(rows []evidence.DiagnosticRow, err error, elapsed ...time.Duration) core.Observation {
	if len(rows) > evidence.DiagnosticRowLimit {
		rows, err = rows[:evidence.DiagnosticRowLimit], evidence.Budget
	}
	err = windowsInventoryError(err)
	data := evidence.DiagnosticDataset{
		Check: s.check, Provider: s.id, Scope: s.scope, Observed: time.Now().UTC(),
		Complete: err == nil, Reason: windowsMissing(err), Native: windowsErrorCode(err),
		Rows: append([]evidence.DiagnosticRow{}, rows...),
	}
	if len(elapsed) != 0 {
		data.DurationMS = elapsed[0].Milliseconds()
	}
	for i := range data.Rows {
		data.Rows[i].Values = maps.Clone(data.Rows[i].Values)
		data.Rows[i].Missing = maps.Clone(data.Rows[i].Missing)
	}
	if data.Complete {
		for _, row := range rows {
			if row.Reason.Valid() && row.Reason != evidence.NotApplicable || incompleteDiagnosticFields(row.Missing) {
				data.Complete, data.Reason = false, evidence.Partial
				break
			}
		}
	}
	var issue error
	if data.Reason.Valid() {
		issue = data.Reason
	}
	return waveObservation(s.capabilityID(), data, len(rows), issue, rows != nil || err == nil)
}

func incompleteDiagnosticFields(fields map[string]evidence.Reason) bool {
	for _, reason := range fields {
		if reason != evidence.NotApplicable {
			return true
		}
	}
	return false
}

func (a *App) registerDiagnosticSources() error {
	r := a.Registry()
	for _, source := range diagnosticSources {
		capability := core.Capability{ID: source.capabilityID(), Name: source.capability, Category: "diagnostics", Description: source.scope,
			Platforms: []string{"windows"}, Permissions: []string{"current Windows token and source ACL"}, Unit: "count"}
		if err := r.RegisterCapability(capability); err != nil {
			return err
		}
		if err := r.Register(core.Provider{
			Metadata: core.Metadata{ID: source.id, Name: source.scope, Platforms: capability.Platforms, Capabilities: []string{capability.ID},
				Priority: 100, Timeout: source.budget, Interval: 2 * time.Second},
			Collect: func(ctx context.Context) (core.Observation, error) {
				started := time.Now()
				var actions []security.Object
				ctx = context.WithValue(ctx, diagnosticCheckpointKey{}, func(rows []evidence.DiagnosticRow) {
					obs := source.observation(rows, evidence.Partial, time.Since(started))
					if source.id == "PV03" {
						obs.Data = taskDiagnosticPayload{obs.Data.(evidence.DiagnosticDataset), slices.Clone(actions)}
					}
					core.PublishObservation(ctx, obs)
				})
				if source.id == "PV03" {
					ctx = context.WithValue(ctx, diagnosticPrivateKey{}, func(values []security.Object) { actions = values })
				}
				rows, err := source.read(ctx, a)
				obs := source.observation(rows, err, time.Since(started))
				if source.id == "PV03" {
					obs.Data = taskDiagnosticPayload{obs.Data.(evidence.DiagnosticDataset), actions}
				}
				return obs, capabilityError(windowsInventoryError(err))
			},
		}); err != nil {
			return err
		}
	}
	return nil
}

func (a *App) attachDiagnosticChecks(checks []scan.Check) []scan.Check {
	for _, spec := range diagnosticChecks {
		checks = append(checks, scan.Check{ID: spec.id, Name: spec.name, Description: spec.description, Category: spec.category,
			Profiles: spec.profiles, Platform: "windows", Timeout: 12 * time.Second, Cost: "moderate", ReadOnly: true, ExtendedOnly: true})
	}
	for i, check := range checks {
		var sources []diagnosticSource
		for _, source := range diagnosticSources {
			if source.check == check.ID {
				sources = append(sources, source)
				check.Fields = append(check.Fields, evidence.Field{ID: source.capabilityID(), Scope: source.id})
				if check.ExtendedOnly {
					check.Capabilities = append(check.Capabilities, source.capabilityID())
				}
			}
		}
		if len(sources) == 0 {
			continue
		}
		base := check.Run
		check.Run = func(ctx context.Context, input scan.Input) scan.Result {
			if !input.Extended {
				return base(ctx, input)
			}
			result := scan.Result{Status: scan.Info}
			if base != nil {
				result = base(ctx, input)
			}
			if result.Intelligence == nil || !hasDiagnostic(result.Intelligence.Diagnostics, "PV03") {
				a.collectDiagnostics(ctx, &result, sources)
			}
			if check.ID == "system.software" {
				attachMSIRegistry(&result)
			}
			if base == nil {
				total := 0
				incomplete := 0
				for _, dataset := range result.Intelligence.Diagnostics {
					total += len(dataset.Rows)
					if !dataset.Complete && dataset.Reason != evidence.NotApplicable {
						incomplete++
						result.Missing = dataset.Reason
					}
				}
				result.Summary = fmt.Sprintf("%d observations from %d sources", total, len(sources))
				if incomplete > 0 {
					if incomplete > 1 {
						result.Missing = evidence.Partial
					}
					result.Status = scan.Unavailable
					result.Summary += fmt.Sprintf("; %d incomplete (%s)", incomplete, result.Missing)
				}
			}
			attachHardwareWarnings(&result)
			return result
		}
		checks[i] = check
	}
	return checks
}

func attachHardwareWarnings(result *scan.Result) {
	for _, ds := range result.Intelligence.Diagnostics {
		if ds.Provider != "PV14" && ds.Provider != "PV17" {
			continue
		}
		for _, row := range ds.Rows {
			assessment := evidence.AssessHardware(ds, row, time.Now(), 10*time.Second)
			if assessment.State != evidence.HardwareWarning && assessment.State != evidence.HardwareCritical {
				continue
			}
			if len(result.Evidence) >= 32 {
				return
			}
			if assessment.State == evidence.HardwareCritical {
				result.Status = scan.Error
			} else if result.Status != scan.Error {
				result.Status = scan.Warning
			}
			if len(result.Evidence) == 0 {
				result.Summary = assessment.Text
			}
			for _, field := range assessment.Fields {
				result.Evidence = append(result.Evidence, scan.Evidence{Source: ds.Provider, Object: row.Entity,
					Value: field + "=" + row.Values[field], ObservedAt: ds.Observed})
			}
		}
	}
}

func hasDiagnostic(values []evidence.DiagnosticDataset, id string) bool {
	for _, value := range values {
		if value.Provider == id {
			return true
		}
	}
	return false
}

func (a *App) collectDiagnostics(ctx context.Context, result *scan.Result, sources []diagnosticSource) ([]security.Object, error) {
	var actions []security.Object
	var taskErr error
	r := a.Registry()
	var ids []string
	for _, source := range sources {
		if r.AllowsProvider(source.capabilityID(), source.id) {
			ids = append(ids, source.id)
		}
	}
	earliest := time.Now().Add(-2 * time.Second)
	r.Poll(ctx, ids, false, false, true)
	if result.Intelligence == nil {
		result.Intelligence = &evidence.WindowsIntelligence{Version: evidence.WindowsIntelligenceVersion}
	}
	for _, source := range sources {
		var data evidence.DiagnosticDataset
		if !r.AllowsProvider(source.capabilityID(), source.id) {
			if source.id == "PV03" {
				taskErr = evidence.Disabled
			}
			data = source.observation(nil, evidence.Disabled).Data.(evidence.DiagnosticDataset)
		} else {
			value, err := r.DataSince(source.id, earliest)
			var ok bool
			data, ok = value.(evidence.DiagnosticDataset)
			if payload, found := value.(taskDiagnosticPayload); found {
				data, ok, actions, taskErr = payload.data, true, payload.actions, err
			} else if source.id == "PV03" {
				taskErr = err
			}
			if !ok {
				if ctx.Err() != nil {
					err = ctx.Err()
				} else if err == nil {
					err = evidence.Unknown
				}
				data = source.observation(nil, err).Data.(evidence.DiagnosticDataset)
			}
		}
		result.Intelligence.Diagnostics = append(result.Intelligence.Diagnostics, data)
		field := evidence.Observation{Field: evidence.Field{ID: source.capabilityID(), Scope: source.id}, Provider: source.id,
			Reason: data.Reason, Native: data.Native, State: evidence.Missing}
		field.SetTime(data.Observed)
		if data.Complete || len(data.Rows) > 0 {
			n := int64(len(data.Rows))
			field.Value, field.State = &n, evidence.Observed
			if !data.Complete {
				field.State = evidence.Incomplete
			}
		}
		result.Observations = append(result.Observations, field)
	}
	result.Attempts = append(result.Attempts, waveAttempts(r, ids...)...)
	return actions, taskErr
}

func factRow(id string) evidence.DiagnosticRow {
	return evidence.DiagnosticRow{Entity: safeFact(id, 160), Values: map[string]string{}, Missing: map[string]evidence.Reason{}}
}

func safeFact(value string, limit int) string {
	value = strings.TrimSpace(strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, value))
	for len(value) > limit {
		last := 0
		for pos := range value {
			if pos > limit {
				break
			}
			last = pos
		}
		if last == 0 {
			return ""
		}
		value = value[:last]
	}
	return value
}

func fact(row evidence.DiagnosticRow, key string, value any) {
	row.Values[key] = safeFact(fmt.Sprint(value), 512)
}

func textFact(row evidence.DiagnosticRow, key, value string, missing evidence.Reason) {
	if strings.TrimSpace(value) == "" {
		row.Missing[key] = missing
	} else {
		fact(row, key, value)
	}
}
