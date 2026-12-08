// SPDX-License-Identifier: GPL-3.0-only

package intelligence

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"nacht/internal/evidence"
	"nacht/internal/scan"
)

type projection struct {
	observations    []Observation
	edges           []Edge
	omitted         int
	snapshot        string
	window          Window
	key             []byte
	boot            string
	bootStartedNear time.Time
}

func (p *projection) add(o Observation) {
	if len(p.observations) == MaxObservations*2 {
		p.omitted++
		return
	}
	o.Snapshot = p.snapshot
	if o.State == "" {
		o.State = evidence.Observed
	}
	if o.Sensitivity == "" {
		o.Sensitivity = "local-diagnostic"
	}
	if o.Reliability == "" {
		o.Reliability = "direct"
	}
	p.observations = append(p.observations, o)
}

func (p *projection) edge(a, b Entity, kind, source, status string, reason evidence.Reason, window Window) {
	if len(p.edges) == MaxEdges*2 {
		p.omitted++
		return
	}
	if status == evidence.Linked && !p.window.contains(window.End) {
		status, reason = evidence.Unresolved, evidence.Stale
	}
	p.edges = append(p.edges, Edge{a, b, kind, p.snapshot, source, status, reason, window})
}

func (p *projection) private(kind, id, quality string) Entity {
	if id == "" {
		return Entity{}
	}
	return Entity{Kind: kind, ID: PrivateID(p.key, kind, id), Quality: quality}
}

func (p *projection) observation(entity Entity, field, source, scope, provenance string, at time.Time, window Window, v Value, reason evidence.Reason) {
	o := Observation{Entity: entity, Field: field, Provider: source, Scope: scope, Provenance: provenance, At: at, Collected: at, Window: window, Value: &v}
	if reason.Valid() {
		o.State, o.Reason = evidence.Missing, reason
	}
	p.add(o)
}

var host = Entity{Kind: "system", ID: "local", Quality: "exact"}

func processEntity(id *evidence.ProcessIdentity) Entity {
	if id == nil || id.ID == "" || evidence.NewProcessIdentity(id.PID, id.Created, id.Boot).ID != id.ID {
		return Entity{}
	}
	return Entity{Kind: "process", ID: id.ID, Quality: "exact", Boot: id.Boot}
}

func normalize(record scan.Record, key []byte, boot string, add func(*projection)) Graph {
	p := projection{snapshot: record.ID, window: Window{record.Started, record.Completed}, key: key, boot: boot}
	if add != nil {
		add(&p)
	}
	if record.Extended != nil {
		if w := record.Extended.Windows; w != nil {
			p.windows(w)
		}
		for _, o := range record.Extended.Observations {
			at := time.Time{}
			if o.At != nil {
				at = *o.At
			}
			v := Value{}
			state, reason := o.State, o.Reason
			switch {
			case o.Value != nil && *o.Value >= 0:
				v = Unsigned(uint64(*o.Value))
			case o.Field.ID == "check.execution" && o.State == evidence.Observed:
				v = Boolean(true)
			case o.State == evidence.Observed:
				state, reason = evidence.Missing, evidence.Unknown
			}
			provider := o.Provider
			if provider == "" {
				provider = "scan-engine"
			}
			p.add(Observation{Entity: host, Field: "coverage." + o.Field.ID, Provider: provider, Scope: o.CheckID + "/" + o.Scope, Provenance: o.ID,
				At: at, Collected: at, Window: Window{at, at}, Value: &v, State: state, Reason: reason, Reliability: "indirect"})
		}
	}
	g := NewGraph(p.snapshot, p.window, p.observations, p.edges)
	g.Omitted += p.omitted
	return g
}

func (p *projection) windows(w *evidence.WindowsIntelligence) {
	if w.Events != nil {
		b := w.Events
		fetch := Window{b.Window.Start, b.Window.End}
		for _, c := range b.Channels {
			reason := c.Reason
			if reason == "" && (!c.Queried || !c.Complete || c.Truncated) {
				reason = evidence.Partial
			}
			p.observation(host, "coverage.event_log", b.Source, c.Channel, "event-channel", b.Collected, Window{b.Collected, b.Collected}, Unsigned(uint64(max(0, c.Count))), reason)
		}
		for _, e := range b.Records {
			if !e.LocalOrigin || e.Identity != e.Key() {
				continue
			}
			entity := Entity{Kind: "event", ID: e.Identity, Quality: "exact"}
			v := Unsigned(uint64(e.ID))
			p.add(Observation{Entity: entity, Field: "event.id", Provider: b.Source, Scope: e.Channel, Provenance: e.Identity, At: e.Created, Collected: b.Collected, Window: fetch, Value: &v})
			if e.Interpretation == "unclean_restart_reported" && e.Channel == "System" && e.Provider == "Microsoft-Windows-Kernel-Power" && e.ID == 41 {
				category := Text("unattributed_restart")
				p.add(Observation{Entity: entity, Field: "event.classification", Provider: b.Source, Scope: e.Channel, Provenance: e.Identity, At: e.Created, Collected: b.Collected, Window: fetch, Value: &category})
				if code, ok := e.Data["BugcheckCode"]; ok {
					value := Unsigned(uint64(code))
					p.add(Observation{Entity: entity, Field: "event.bugcheck_code", Provider: b.Source, Scope: e.Channel, Provenance: e.Identity, At: e.Created, Collected: b.Collected, Window: fetch, Value: &value})
				}
			}
		}
	}
	bound := map[string]Entity{}
	if b := w.Processes; b != nil {
		for _, r := range b.Rows {
			entity := processEntity(r.Identity)
			if entity.ID == "" {
				entity = Entity{Kind: "process", ID: token(p.snapshot, strconv.FormatUint(uint64(r.PID), 10)), Quality: "unresolved"}
			}
			bound[entity.ID] = entity
			p.observation(entity, "process.present", b.Source, "process-table", "process-instance", r.Observed, Window{b.Start, b.End}, Boolean(true), r.Reason)
		}
	}
	for _, link := range w.Relationships {
		if link.Event == "" {
			continue
		}
		p.edge(Entity{Kind: "event", ID: link.Event, Quality: "exact"}, bound[link.Process], "process_creation", "event-log and GetProcessTimes", link.Status, link.Reason, p.window)
	}
	if w.Network != nil {
		for _, r := range w.Network.Rows {
			at := r.End
			window := Window{r.Start, r.End}
			entity := Entity{Kind: "endpoint", ID: token(p.snapshot, strconv.Itoa(r.Row)), Quality: "exact"}
			p.observation(entity, "network.protocol", w.Network.Source, "endpoint-table", "IP Helper row", at, window, Text(r.Protocol), "")
			p.edge(entity, processEntity(r.Process), "endpoint_owner", w.Network.Source, r.Status, r.Reason, window)
		}
	}

	adapters := map[string]bool{}
	thermalAlerts := map[string]bool{}
	devices := map[string][]pciDeviceObservation{}
	if p.boot != "" {
		for _, ds := range w.Diagnostics {
			if !p.window.contains(ds.Observed) {
				continue
			}
			for _, r := range ds.Rows {
				if ds.Provider == "PV14" && r.Entity != "" {
					adapters[r.Entity] = r.Values["software_adapter"] != "true"
					if assessment := evidence.AssessHardware(ds, r, p.window.End, 10*time.Second); assessment.State == evidence.HardwareWarning {
						thermalAlerts[r.Entity] = true
					}
				}
				if ds.Provider == "PV10" && r.Values["kind"] == "device_node" && r.Values["present"] == "true" &&
					r.DeviceInstance != "" && r.Values["pci_component"] != "" {
					key := r.Values["pci_component"]
					arrival, _ := time.Parse(time.RFC3339Nano, r.Values["last_arrival_at"])
					presentAt, _ := time.Parse(time.RFC3339Nano, r.Values["presence_snapshot_started_at"])
					entity := p.private("device", r.DeviceInstance, "exact")
					entity.Boot = p.boot
					devices[key] = append(devices[key], pciDeviceObservation{entity, arrival, presentAt, ds.Observed})
				}
			}
		}
	}
	for _, ds := range w.Diagnostics {
		reason := ds.Reason
		if !ds.Complete && reason == "" {
			reason = evidence.Partial
		}
		p.observation(host, "coverage.dataset", ds.Provider, ds.Check, ds.Scope, ds.Observed, Window{ds.Observed, ds.Observed}, Unsigned(uint64(len(ds.Rows))), reason)
		if ds.Provider == "PV05-failures" {
			p.failureEvents(ds, devices)
		} else {
			p.dataset(ds, adapters)
			p.hardwareMeasurements(ds, adapters, thermalAlerts)
		}
	}
}

func (p *projection) hardwareMeasurements(ds evidence.DiagnosticDataset, adapters map[string]bool, thermalAlerts map[string]bool) {
	if ds.Provider != "PV14" && ds.Provider != "PV15-nvml" && ds.Provider != "PV17" {
		return
	}
	win := Window{ds.Observed, ds.Observed}
	disks := map[string]int{}
	if ds.Provider == "PV17" {
		for _, row := range ds.Rows {
			if row.StorageIdentity != "" {
				disks[strings.ToUpper(row.StorageIdentity)]++
			}
		}
	}
	for _, row := range ds.Rows {
		var entity Entity
		scope := ds.Scope
		switch ds.Provider {
		case "PV14":
			if !adapters[row.Entity] {
				continue
			}
			entity = p.private("adapter", row.Entity, "exact")
			entity.Boot = p.boot
		case "PV15-nvml":
			entity = p.private("nvidia-gpu", row.DeviceInstance, "exact")
			if luid := row.Values["adapter_luid"]; adapters[luid] && entity.ID != "" {
				adapter := p.private("adapter", luid, "exact")
				adapter.Boot = p.boot
				p.edge(entity, adapter, "gpu_compute_adapter", "CUDA UUID and DXGI LUID", evidence.Linked, "", win)
			}
		case "PV17":
			if disks[strings.ToUpper(row.StorageIdentity)] == 1 {
				entity = p.private("storage-device", row.StorageIdentity, "exact")
			}
			if entity.ID == "" && row.Values["kind"] == "disk" {
				entity = p.private("storage-device", row.Entity, "scoped")
			}
		}
		if entity.ID == "" {
			continue
		}
		busy, busyErr := strconv.ParseFloat(row.Values["gpu_busy_percent"], 64)
		comparable := ds.Provider == "PV15-nvml" && busyErr == nil && busy >= 0 && busy <= 100 &&
			adapters[row.Values["adapter_luid"]] && !thermalAlerts[row.Values["adapter_luid"]]
		if comparable {
			scope = fmt.Sprintf("nvml/gpu-busy-band-%d", min(4, int(busy/20)))
		}
		for _, sensor := range evidence.HardwareSensors(ds, row, p.window.End, 10*time.Second) {
			field := "hardware." + sensor.Metric
			value := Value{}
			var source string
			if ds.Provider == "PV14" {
				source = "windows-wddm-perf"
			}
			if sensor.Number != nil {
				value = Number(*sensor.Number)
			} else if sensor.Counter != "" {
				value = Text(sensor.Counter.String())
			}
			switch sensor.Metric {
			case "gpu.temperature", "gpu.busy", "gpu.power", "gpu.graphics_clock", "gpu.memory_clock", "gpu.framebuffer_used":
				if comparable {
					field = "baseline." + sensor.Metric
					if bytes, err := strconv.ParseUint(sensor.Counter.String(), 10, 52); err == nil {
						value = Number(float64(bytes))
					}
				}
			}
			o := Observation{Entity: entity, Field: field, Provider: ds.Provider, Source: source, Unit: sensor.Unit, Scope: scope,
				Value: &value, At: sensor.Observed, Collected: sensor.Observed, Window: win, Provenance: ds.Scope + "/" + sensor.Metric}
			if sensor.Reason.Valid() {
				o.State, o.Reason = evidence.Missing, sensor.Reason
			}
			p.add(o)
		}
	}
}

type fieldSpec struct{ key, kind, unit string }

var diagnosticFields = map[string][]fieldSpec{
	"PV09":          {{"commit_total_bytes", "unsigned", "bytes"}, {"commit_limit_bytes", "unsigned", "bytes"}, {"commit_peak_bytes", "unsigned", "bytes"}, {"commit_headroom_bytes", "unsigned", "bytes"}},
	"PV19":          {{"ac_line", "text", ""}},
	"PV14":          {{"vendor_id", "text", ""}, {"device_id", "text", ""}, {"dedicated_video_bytes", "unsigned", "bytes"}, {"software_adapter", "boolean", ""}},
	"PV07":          {{"engine_utilization_percent", "number", "%"}},
	"PV17":          {{"filesystem_dirty", "boolean", ""}, {"extent_count", "unsigned", "count"}, {"length_bytes", "unsigned", "bytes"}, {"offset_bytes", "unsigned", "bytes"}, {"nvme_temperature_kelvin", "unsigned", "K"}},
	"PV02":          {{"start_type", "text", ""}, {"state", "text", ""}},
	"PV03":          {{"enabled", "boolean", ""}, {"hidden", "boolean", ""}, {"action_count", "unsigned", "count"}},
	"PV10":          {{"present", "boolean", ""}, {"problem_code", "unsigned", ""}},
	"PV21-msi":      {{"version", "text", ""}},
	"PV21-msix":     {{"version", "text", ""}},
	"PV23-firewall": {{"enabled", "boolean", ""}},
	"PV23-wsc":      {{"firewall", "text", ""}, {"antivirus", "text", ""}, {"product_state", "text", ""}, {"signature_state", "text", ""}},
	"PV23-defender": {{"real_time_enabled", "boolean", ""}, {"antivirus_enabled", "boolean", ""}, {"tamper_protection", "boolean", ""}},
	"PV24":          {{"secure_boot_enabled", "boolean", ""}, {"present", "boolean", ""}},
}

func scalar(spec fieldSpec, s string) (Value, error) {
	switch spec.kind {
	case "text":
		if s == "" || len(s) > 160 {
			return Value{}, evidence.Malformed
		}
		return Text(s), nil
	case "unsigned":
		n, e := strconv.ParseUint(s, 10, 64)
		return Unsigned(n), e
	case "number":
		n, e := strconv.ParseFloat(s, 64)
		return Number(n), e
	default:
		b, e := strconv.ParseBool(s)
		return Boolean(b), e
	}
}

func (p *projection) dataset(ds evidence.DiagnosticDataset, adapters map[string]bool) {
	window := Window{ds.Observed, ds.Observed}
	disks, ambiguousDisks := map[string]Entity{}, map[string]bool{}
	if ds.Provider == "PV17" {
		for _, r := range ds.Rows {
			if r.Values["kind"] != "disk" || r.Values["disk_number"] == "" || r.Values["device_node"] == "" {
				continue
			}
			num := r.Values["disk_number"]
			disk := p.private("disk", r.Values["device_node"], "exact")
			if prior := disks[num]; prior.ID != "" && prior != disk {
				ambiguousDisks[num] = true
			}
			disks[num] = disk
		}
	}
	for _, r := range ds.Rows {
		entity := host
		switch ds.Provider {
		case "PV14", "PV07":
			luid := r.Entity
			if ds.Provider == "PV07" {
				luid = r.Values["adapter_luid"]
			}
			adapter := p.private("adapter", luid, "exact")
			adapter.Boot = p.boot
			if ds.Provider == "PV14" || r.Values["kind"] == "adapter_memory_node0" {
				entity = adapter
			} else {
				entity = p.private("gpu-engine-sample", p.snapshot+"/"+r.Entity, "exact")
				entity.Boot = p.boot
				status, reason := evidence.Unresolved, evidence.WindowInsufficient
				if adapters[luid] {
					status, reason = evidence.Linked, ""
				}
				p.edge(entity, adapter, "engine_adapter", "DXGI and WDDM adapter LUID", status, reason, window)
			}
		case "PV02":
			entity = p.private("service", r.Entity, "exact")
		case "PV03":
			if r.Values["kind"] != "registered_task" {
				continue
			}
			entity = p.private("task", r.Entity, "scoped")
		case "PV10":
			if r.DeviceInstance != "" {
				entity = p.private("device", r.DeviceInstance, "exact")
				entity.Boot = p.boot
			} else {
				entity = p.private("device", r.Entity, "scoped")
			}
		case "PV21-msi":
			if r.Values["product_code"] == "" {
				continue
			}
			entity = p.private("application", ds.Provider+"/"+r.Entity, "exact")
			if view := r.Values["uninstall_registry_view"]; view == "machine (64-bit)" || view == "machine (32-bit)" {
				uninstall := p.private("application-registration", view+"/"+r.Values["product_code"], "exact")
				p.edge(entity, uninstall, "msi_registry_registration", "MSI product code and machine registry view", evidence.Linked, "", window)
			}
		case "PV21-msix":
			if r.Values["package_full_name"] == "" {
				continue
			}
			entity = p.private("application", ds.Provider+"/"+r.Entity, "exact")
			if family := r.Values["package_family"]; family != "" {
				p.edge(entity, p.private("package-family", family, "exact"), "package_family", "WinRT package identity", evidence.Linked, "", window)
			}
		case "PV23-wsc", "PV23-defender", "PV24":
			entity = p.private("security-observation", ds.Provider+"/"+r.Entity, "scoped")
		case "PV23-firewall":
			entity = p.private("firewall-profile", r.Entity, "exact")
		case "PV17":
			switch r.Values["kind"] {
			case "disk":
				entity = p.private("disk", r.Values["device_node"], "exact")
			case "volume":
				entity = p.private("volume", r.Entity, "exact")
			case "volume_extent":
				volume := p.private("volume", r.Values["volume_guid"], "exact")
				number := r.Values["disk_number"]
				state, reason := evidence.Linked, evidence.Reason("")
				disk := disks[number]
				if ambiguousDisks[number] {
					state, reason, disk = evidence.Ambiguous, evidence.Partial, Entity{}
				} else if disk.ID == "" {
					state, reason = evidence.Unresolved, evidence.ObjectAbsent
				}
				p.edge(volume, disk, "volume_extent", ds.Provider+"/"+token(r.Entity), state, reason, window)
				entity = p.private("extent", p.snapshot+"/"+r.Entity, "scoped")
			}
		}
		for _, spec := range diagnosticFields[ds.Provider] {
			raw, exists := r.Values[spec.key]
			reason := r.Missing[spec.key]
			if !exists && !reason.Valid() {
				continue
			}
			v, err := scalar(spec, raw)
			if spec.key == "version" && strings.IndexFunc(raw, func(r rune) bool { return (r < '0' || r > '9') && r != '.' }) >= 0 {
				v, err = Value{}, evidence.Malformed
			}
			if err != nil && !reason.Valid() {
				reason = evidence.Malformed
			}
			o := Observation{Entity: entity, Field: "diagnostic." + spec.key, Provider: ds.Provider, Scope: ds.Check, Provenance: ds.Scope,
				At: ds.Observed, Collected: ds.Observed, Window: window, Value: &v, Unit: spec.unit}
			if reason.Valid() {
				o.State, o.Reason = evidence.Missing, reason
			}
			p.add(o)
		}
	}
}

type pciDeviceObservation struct {
	entity                       Entity
	arrival, presentAt, observed time.Time
}

func (p *projection) failureEvents(ds evidence.DiagnosticDataset, devices map[string][]pciDeviceObservation) {
	var bootAt time.Time
	var bootRecord uint64
	usableSystemQuery := false
	for _, row := range ds.Rows {
		if row.Entity == "System" && row.Values["kind"] == "channel_coverage" {
			usableSystemQuery = row.Values["malformed_records"] == "0" &&
				(row.Values["query_complete_for_retained_records"] == "true" || row.Values["truncated"] == "true" && row.Reason == evidence.Budget)
		}
		if row.Values["classification"] != "boot_started" || row.Values["channel"] != "System" ||
			row.Values["provider"] != "Microsoft-Windows-Kernel-General" || row.Values["event_id"] != "12" {
			continue
		}
		sequence, _ := strconv.ParseUint(row.Values["record_id"], 10, 64)
		at, err := time.Parse(time.RFC3339Nano, row.Values["occurred_at"])
		if err == nil && sequence > bootRecord {
			bootAt, bootRecord = at, sequence
		}
	}
	for _, r := range ds.Rows {
		category := r.Values["classification"]
		switch category {
		case "unattributed_restart", "planned_transition_requested", "hardware_error_report", "display_recovery", "application_failure", "reported_application_failure":
		default:
			continue
		}
		at, _ := time.Parse(time.RFC3339Nano, r.Values["occurred_at"])
		entity := Entity{Kind: "event", ID: r.Entity, Quality: "exact"}
		if category == "hardware_error_report" || category == "display_recovery" {
			target := Entity{}
			status, reason := evidence.Unresolved, evidence.Unsupported
			through := ds.Observed
			source := ds.Provider
			if category == "hardware_error_report" && r.Values["channel"] == "System" &&
				r.Values["provider"] == "Microsoft-Windows-WHEA-Logger" && r.Values["event_id"] == "17" &&
				r.Values["pci_component"] != "" {
				sequence, _ := strconv.ParseUint(r.Values["record_id"], 10, 64)
				candidates := devices[r.Values["pci_component"]]
				source = "WHEA PCI component and present SetupAPI device within the same boot"
				switch {
				case p.boot == "" || p.bootStartedNear.IsZero() || bootAt.Sub(p.bootStartedNear).Abs() > 2*time.Minute ||
					!usableSystemQuery || bootRecord == 0 || sequence <= bootRecord ||
					!at.After(bootAt) || at.After(ds.Observed) || !p.window.contains(ds.Observed):
					reason = evidence.WindowInsufficient
				case len(candidates) == 0:
					reason = evidence.ObjectAbsent
				case len(candidates) > 1:
					status, reason = evidence.Ambiguous, evidence.Partial
				default:
					dev := candidates[0]
					if dev.arrival.IsZero() || dev.arrival.After(at) || dev.presentAt.Before(at) || dev.presentAt.After(dev.observed) {
						reason = evidence.WindowInsufficient
					} else {
						target, status, reason = dev.entity, evidence.Linked, ""
						entity.Boot = p.boot
						if dev.observed.After(through) {
							through = dev.observed
						}
					}
				}
			}
			p.edge(entity, target, "event_affected_entity", source, status, reason, Window{at, through})
		}
		v := Text(category)
		p.add(Observation{Entity: entity, Field: "event.classification", Provider: ds.Provider, Scope: r.Values["channel"], Provenance: r.Entity,
			At: at, Collected: ds.Observed, Window: Window{ds.Observed.Add(-7*24*time.Hour - time.Second), ds.Observed}, Value: &v})
		if raw := r.Values["related_entity"]; raw != "" {
			related := p.private("event-reported-entity", raw, "scoped")
			p.edge(entity, related, "event_reports_entity", ds.Provider, evidence.Unresolved, evidence.WindowInsufficient, Window{at, at})
		}
	}
}

type Conflict struct {
	Field  string `json:"field"`
	First  string `json:"first"`
	Second string `json:"second"`
}

// Conflicts uses an interval sweep per exact scope. The two farthest-reaching
// distinct values suffice to expose each incoming observation with disagreement.
func Conflicts(g Graph) []Conflict {
	type item struct {
		o            Observation
		group, value string
	}
	var items []item
	for _, o := range g.Observations {
		if usable(o) && o.Entity.Quality == "exact" {
			val, _ := json.Marshal(o.Value)
			items = append(items, item{o, fmt.Sprintf("%s/%s/%s/%s/%s", o.Entity.key(), o.Field, o.Unit, o.Value.Kind, o.Scope), string(val)})
		}
	}
	slices.SortFunc(items, func(a, b item) int {
		return cmp.Or(cmp.Compare(a.group, b.group), a.o.Window.Start.Compare(b.o.Window.Start), cmp.Compare(a.o.ID, b.o.ID))
	})
	out := []Conflict{}
	var first, second item
	for _, i := range items {
		if i.group != first.group {
			first, second = i, item{}
			continue
		}
		candidate := first
		if candidate.value == i.value {
			candidate = second
		}
		if candidate.group != "" && comparable(candidate.o, i.o) && len(out) < MaxResults {
			out = append(out, Conflict{i.o.Field, candidate.o.ID, i.o.ID})
		}
		switch {
		case i.value == first.value:
			if i.o.Window.End.After(first.o.Window.End) {
				first = i
			}
		case i.o.Window.End.After(first.o.Window.End):
			first, second = i, first
		case second.group == "" || i.o.Window.End.After(second.o.Window.End):
			second = i
		}
	}
	return out
}

func isHex(s string, n int) bool {
	return len(s) == n && strings.IndexFunc(s, func(r rune) bool { return (r < '0' || r > '9') && (r < 'a' || r > 'f') }) < 0
}
