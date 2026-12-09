// SPDX-License-Identifier: GPL-3.0-only

package tui

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"nacht/internal/display"
	"nacht/internal/evidence"
	"nacht/internal/telemetry"
)

const hardwarePeriod = 4 * time.Second

type hardwareView struct {
	fast, inventory []evidence.DiagnosticDataset
	seen            [2]time.Time
	loading         [2]bool
	detailKey       string
	history         map[string][]hardwarePoint
}

type hardwarePoint struct {
	at                         time.Time
	temp, busy                 reading
	tempProvider, busyProvider string
}

type hardwareMsg struct {
	index    int
	datasets []evidence.DiagnosticDataset
	err      error
}

func (m *model) refreshHardware(force bool) tea.Cmd {
	var cmds []tea.Cmd
	for index, interval := range []time.Duration{hardwarePeriod, 45 * time.Second} {
		if m.hardware.loading[index] || !force && time.Since(m.hardware.seen[index]) < interval {
			continue
		}
		m.hardware.loading[index] = true
		cmds = append(cmds, m.fetchHardware(index))
	}
	return tea.Batch(cmds...)
}

func (m model) fetchHardware(index int) tea.Cmd {
	ctx, a := m.ctx, m.app
	return func() tea.Msg {
		data, err := a.HardwareDatasets(ctx, index == 1)
		return hardwareMsg{index, data, err}
	}
}

func (m *model) acceptHardware(msg hardwareMsg) {
	h := &m.hardware
	h.loading[msg.index] = false
	h.seen[msg.index] = time.Now()
	if msg.err != nil && len(msg.datasets) == 0 {
		m.issues[hardwareTab] = msg.err.Error()
	}
	if msg.index == 1 {
		h.inventory = msg.datasets
		return
	}
	h.fast = msg.datasets
	next := map[string][]hardwarePoint{}
	for _, gpu := range hardwareGPUs(h.fast, nil, time.Now()) {
		samples := h.history[gpu.id]
		temp, usage := gpu.measurements["gpu.temperature"], gpu.measurements["gpu.busy"]
		if usage.Number == nil {
			usage = gpu.measurements["gpu.engine_peak"]
		}
		at := gpu.at
		if at.IsZero() {
			continue
		}
		if len(samples) == 0 || at.After(samples[len(samples)-1].at) {
			point := hardwarePoint{at: at, tempProvider: temp.Provider, busyProvider: usage.Provider}
			if temp.Number != nil {
				point.temp = reading{*temp.Number, true}
			}
			if usage.Number != nil {
				point.busy = reading{*usage.Number, true}
			}
			samples = append(samples, point)
			samples = samples[max(0, len(samples)-128):]
		}
		next[gpu.id] = samples
	}
	h.history = next
}

func (h hardwareView) caption() string {
	if h.loading[0] || h.loading[1] {
		return "Collecting hardware data"
	}
	return "Live readings and health evidence"
}

type hardwareGPU struct {
	id, title    string
	vendor       string
	at           time.Time
	health       evidence.HardwareAssessment
	measurements map[string]evidence.SensorObservation
	details      []string
}

func hardwareGPUs(datasets []evidence.DiagnosticDataset, legacy []telemetry.GPU, now time.Time) []*hardwareGPU {
	byID := map[string]*hardwareGPU{}
	var cards []*hardwareGPU
	add := func(id, title string) *hardwareGPU {
		card := &hardwareGPU{id: id, title: title, measurements: map[string]evidence.SensorObservation{}}
		if card.title == "" {
			card.title = "Graphics adapter"
		}
		byID[id] = card
		cards = append(cards, card)
		return card
	}
	nvmlToCard := map[string]*hardwareGPU{}
	// Establish Windows adapter identities before processing vendor rows.
	sources := slices.Clone(datasets)
	slices.SortStableFunc(sources, func(a, b evidence.DiagnosticDataset) int {
		return strings.Compare(a.Provider, b.Provider)
	})
	for _, ds := range sources {
		if ds.Provider != "PV14" && ds.Provider != "PV15-nvml" {
			continue
		}
		for _, row := range ds.Rows {
			if row.Values["software_adapter"] == "true" || row.Entity == "" {
				continue
			}
			id := row.Entity
			if ds.Provider == "PV15-nvml" && !ds.Observed.After(now) &&
				now.Sub(ds.Observed) <= 12*time.Second && ds.Reason != evidence.Stale {
				luid := row.Values["adapter_luid"]
				if candidate := byID[luid]; candidate != nil && candidate.vendor == "10de" &&
					!candidate.at.After(now) && now.Sub(candidate.at) <= 12*time.Second {
					id = luid
				}
			}
			card := byID[id]
			if card == nil {
				card = add(id, row.Values["description"])
			}
			if ds.Provider == "PV14" {
				card.vendor = row.Values["vendor_id"]
				card.details = append(card.details, "PCI vendor "+row.Values["vendor_id"], "Adapter LUID "+row.Entity)
				card.health = evidence.AssessHardware(ds, row, now, 12*time.Second)
				card.details = appendHardwareFields(card.details, row, []hardwareField{
					{"device_id", "PCI device", ""}, {"pci_bus_device_function", "PCI bus/device/function", ""},
					{"dedicated_video_bytes", "Dedicated capacity", "bytes"}, {"shared_system_bytes", "Shared capacity", "bytes"},
					{"process_node0_local_budget_bytes", "NACHT local memory budget (node 0)", "bytes"},
					{"process_node0_nonlocal_budget_bytes", "NACHT nonlocal memory budget (node 0)", "bytes"},
				})
			} else {
				if row.DeviceInstance != "" {
					nvmlToCard[strings.ToLower(row.DeviceInstance)] = card
				}
				card.details = appendHardwareFields(card.details, row, []hardwareField{
					{"pci_address", "PCI address", ""}, {"provider_version", "NVML version", ""},
				})
			}
			card.at = latestTime(card.at, ds.Observed)
			for _, sensor := range evidence.HardwareSensors(ds, row, now, 12*time.Second) {
				selected := card.measurements[sensor.Metric]
				if selected.Provider == "" || selected.Reason.Valid() && !sensor.Reason.Valid() {
					card.measurements[sensor.Metric] = sensor
				}
				if selected.Number != nil && sensor.Number != nil && selected.Provider != sensor.Provider && *selected.Number != *sensor.Number {
					card.details = append(card.details, fmt.Sprintf("%s differs by source · showing %s in overview", hardwareMetricLabel(sensor.Metric), selected.Provider))
				}
				if !sensor.Reason.Valid() {
					label := hardwareMetricLabel(sensor.Metric)
					card.details = append(card.details, fmt.Sprintf("%s  %s  [%s]", label, formatHardwareSensor(sensor), sensor.Provider))
				}
			}
		}
	}
	for _, ds := range datasets {
		if ds.Provider != "PV07" || now.Sub(ds.Observed) > 12*time.Second {
			continue
		}
		for _, row := range ds.Rows {
			if row.Values["kind"] != "adapter_memory_node0" {
				continue
			}
			if card := byID[row.Values["adapter_luid"]]; card != nil {
				card.details = appendHardwareFields(card.details, row, []hardwareField{
					{"adapter_dedicated_usage_bytes", "WDDM dedicated usage (node 0)", "bytes"},
					{"adapter_shared_usage_bytes", "WDDM shared usage (node 0)", "bytes"},
				})
			}
		}
		for id, peak := range busiestHardwareEngines(ds) {
			if card := byID[id]; card != nil {
				value := peak
				card.measurements["gpu.engine_peak"] = evidence.SensorObservation{
					Number: &value, Unit: "%", Provider: "PV07 WDDM", Observed: ds.Observed,
				}
				card.at = latestTime(card.at, ds.Observed)
				card.details = append(card.details, fmt.Sprintf("Busiest sampled WDDM engine  %.1f %%", peak))
			}
		}
	}
	for _, gpu := range legacy {
		if gpu.ID == "" {
			continue
		}
		card := nvmlToCard[strings.ToLower(gpu.ID)]
		if card == nil {
			// A vendor utility UUID is a usable identity on its own.
			card = add("legacy/"+gpu.ID, gpu.Model)
			card.details = append(card.details, "Vendor identity · Windows adapter link unavailable")
		}
		for _, field := range []struct {
			id    string
			value telemetry.Number
		}{
			{"gpu.busy", gpu.Usage}, {"gpu.temperature", gpu.Temperature}, {"gpu.graphics_clock", gpu.CoreClock},
			{"gpu.memory_clock", gpu.MemoryClock}, {"gpu.power", gpu.Power}, {"gpu.intended_fan_speed", gpu.Fan},
		} {
			p := field.value
			if selected := card.measurements[field.id]; selected.Provider != "" && !selected.Reason.Valid() {
				continue
			}
			if p.Value != nil && !p.CollectedAt.After(now) && now.Sub(p.CollectedAt) <= 12*time.Second {
				card.measurements[field.id] = evidence.SensorObservation{Number: p.Value, Unit: p.Unit, Provider: p.Source, Observed: p.CollectedAt}
				card.details = append(card.details, hardwareMetricLabel(field.id)+"  "+number(p)+"  ["+p.Source+"]")
			}
		}
	}
	for _, card := range cards {
		for _, metric := range []string{"gpu.temperature", "gpu.busy", "gpu.power", "gpu.graphics_clock", "gpu.memory_clock", "gpu.framebuffer_used", "gpu.intended_fan_speed"} {
			sensor := card.measurements[metric]
			if sensor.Number != nil || sensor.Counter != "" || metric == "gpu.busy" && card.measurements["gpu.engine_peak"].Number != nil {
				continue
			}
			reason := sensor.Reason
			if !reason.Valid() {
				reason = evidence.Unsupported
			}
			card.details = append(card.details, hardwareMetricLabel(metric)+"  "+display.NA+" · "+hardwareReason(reason))
		}
	}
	return cards
}

func busiestHardwareEngines(ds evidence.DiagnosticDataset) map[string]float64 {
	// Incomplete process-engine captures do not establish an adapter peak.
	if !ds.Complete {
		return nil
	}
	type key struct{ adapter, engine string }
	engines := map[key]float64{}
	for _, row := range ds.Rows {
		luid := row.Values["adapter_luid"]
		prefix, instance, found := strings.Cut(row.Entity, "/")
		_, engine, parsed := strings.Cut(instance, ":")
		value, err := strconv.ParseFloat(row.Values["engine_utilization_percent"], 64)
		if luid == "" || !found || !parsed || prefix != luid || err != nil || math.IsNaN(value) || value < 0 || value > 100 {
			continue
		}
		engines[key{luid, engine}] += value
	}
	out := map[string]float64{}
	for k, value := range engines {
		out[k.adapter] = max(out[k.adapter], min(100, value))
	}
	return out
}

func latestTime(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}

func hardwareReason(reason evidence.Reason) string {
	switch reason {
	case evidence.SourceAbsent:
		return "Provider unavailable"
	case evidence.Restricted:
		return "Access denied"
	case evidence.ObjectAbsent:
		return "Device absent"
	case evidence.Unsupported:
		return "Unsupported"
	case evidence.Stale:
		return "Stale reading"
	default:
		if reason.Valid() {
			return strings.ReplaceAll(string(reason), "_", " ")
		}
		return "Available"
	}
}

func hardwareMetricLabel(metric string) string {
	if metric == "gpu.engine0_clock" {
		return "WDDM engine 0 clock"
	}
	_, field, _ := strings.Cut(metric, ".")
	return strings.ReplaceAll(field, "_", " ")
}

func formatHardwareSensor(sensor evidence.SensorObservation) string {
	if sensor.Number != nil {
		if sensor.Unit == "P" {
			return fmt.Sprintf("P%.0f", *sensor.Number)
		}
		return fmt.Sprintf("%.1f %s", *sensor.Number, sensor.Unit)
	}
	if sensor.Counter != "" {
		if sensor.Unit == "bytes" {
			if value, err := strconv.ParseUint(sensor.Counter.String(), 10, 64); err == nil {
				return display.Bytes(telemetry.Reading(sensor.Observed, sensor.Metric, "bytes", sensor.Provider, value))
			}
		}
		return sensor.Counter.String() + " " + sensor.Unit
	}
	return display.NA
}

type hardwareField struct{ key, label, unit string }

func appendHardwareFields(details []string, row evidence.DiagnosticRow, fields []hardwareField) []string {
	for _, field := range fields {
		if value, exists := row.Values[field.key]; exists {
			if field.unit == "bytes" {
				if size, err := strconv.ParseUint(value, 10, 64); err == nil {
					value = display.Bytes(telemetry.Reading(time.Time{}, field.key, "bytes", "", size))
				}
			} else if field.unit != "" {
				value += " " + field.unit
			}
			details = append(details, field.label+"  "+value)
		} else if reason := row.Missing[field.key]; reason.Valid() && reason != evidence.NotApplicable {
			details = append(details, field.label+"  "+display.NA+" · "+hardwareReason(reason))
		}
	}
	return details
}

func (m model) hardwareSections() []hardwareSection {
	s := m.snapshot
	now := time.Now()
	health := evidence.HardwareInsufficient
	overview := []string{"Health reflects the readings and events listed here."}
	update := func(status evidence.HardwareAssessment) {
		switch {
		case health == evidence.HardwareCritical:
		case status.State == evidence.HardwareCritical, status.State == evidence.HardwareWarning:
			health = status.State
		case status.State == evidence.HardwareObservation && health != evidence.HardwareWarning:
			health = status.State
		}
	}
	cpuTemp := telemetry.CPUTemperature(s.Sensors)
	topology := display.NA
	if s.CPU.Physical > 0 || s.CPU.Logical > 0 {
		topology = fmt.Sprintf("%s / %s", fmtCount(uint64(max(0, s.CPU.Physical))), fmtCount(uint64(max(0, s.CPU.Logical))))
	}
	cpu := lines("Model", s.CPU.Model, "Manufacturer", s.CPU.Manufacturer, "Cores / threads",
		topology, "Utilization", number(s.CPU.Usage),
		"Reported clock", number(s.CPU.Current), "Maximum clock", number(s.CPU.Max))
	if cpuTemp.Value != nil {
		cpu = append(cpu, "CPU temperature  "+number(cpuTemp)+"  ["+cpuTemp.Source+"]")
	} else {
		cpu = append(cpu, "CPU package temperature  No attributed sensor")
	}
	cpu = append(cpu, "Package power, effective frequency and throttle state  Unavailable")
	for _, core := range s.CPU.PerCore {
		cpu = append(cpu, strings.TrimPrefix(core.Name, "cpu.usage.")+"  "+number(core))
	}
	memory := lines("Physical memory", display.Bytes(s.Memory.Total), "Available", display.Bytes(s.Memory.Available), "Load", number(s.Memory.Usage))
	cards := []hardwareSection{
		{title: "Health & coverage"},
		{title: "CPU", summary: number(s.CPU.Usage) + " · " + display.Text(s.CPU.Model), details: cpu, key: "cpu"},
		{title: "Memory", summary: display.Bytes(s.Memory.Total) + " total · " + display.Bytes(s.Memory.Available) + " available", details: memory},
	}
	gpus := hardwareGPUs(m.hardware.fast, s.GPUs, now)
	for _, gpu := range gpus {
		update(gpu.health)
		summary := []string{}
		usage := "gpu.busy"
		if gpu.measurements[usage].Number == nil {
			usage = "gpu.engine_peak"
		}
		for _, field := range []string{usage, "gpu.temperature", "gpu.power"} {
			sensor := gpu.measurements[field]
			if sensor.Number != nil {
				value := formatHardwareSensor(sensor)
				if field == "gpu.engine_peak" {
					value += " engine peak"
				}
				summary = append(summary, value)
			}
		}
		if len(summary) == 0 {
			summary = append(summary, "Sensor data unavailable")
		}
		details := gpu.details
		if gpu.health.Text != "" {
			details = append([]string{string(gpu.health.State) + " · " + gpu.health.Text}, details...)
		}
		if gpu.health.State == evidence.HardwareWarning {
			overview = append(overview, gpu.title+" · "+gpu.health.Text)
		}
		cards = append(cards, hardwareSection{title: "GPU · " + gpu.title, summary: strings.Join(summary, " · "), details: details, key: gpu.id})
	}
	if len(gpus) == 0 {
		summary := "Collecting adapter inventory"
		if !m.hardware.loading[0] && !m.hardware.seen[0].IsZero() {
			summary = "Adapter inventory unavailable"
		}
		cards = append(cards, hardwareSection{title: "Graphics", summary: summary, details: []string{"See Health & coverage for provider status."}})
	}
	var disks, boards int
	var firmware, devices, events []string
	for _, ds := range m.hardware.inventory {
		for _, row := range ds.Rows {
			switch ds.Provider {
			case "PV17":
				if row.Values["kind"] != "disk" {
					continue
				}
				disks++
				name := display.Text(row.Values["model"])
				if name == display.NA {
					name = "Physical disk"
				}
				status := evidence.AssessHardware(ds, row, now, 60*time.Second)
				update(status)
				if status.State == evidence.HardwareWarning || status.State == evidence.HardwareCritical {
					overview = append(overview, name+" · "+status.Text)
				}
				details := []string{string(status.State) + " · " + status.Text}
				details = appendHardwareFields(details, row, []hardwareField{
					{"bus_type", "Bus", ""}, {"revision", "Firmware", ""},
					{"nvme_critical_warning_bits", "NVMe warning flags", ""}, {"available_spare_threshold_percent", "Spare threshold", "%"},
					{"warning_temperature_kelvin", "Warning temperature", "K"}, {"critical_temperature_kelvin", "Critical temperature", "K"},
					{"power_cycles", "Power cycles", ""}, {"unsafe_shutdowns", "Unsafe shutdowns", ""},
					{"data_units_read_512000_bytes", "Read units (512,000 B)", ""}, {"data_units_written_512000_bytes", "Written units (512,000 B)", ""},
					{"host_reads", "Host read commands", ""}, {"host_writes", "Host write commands", ""},
					{"controller_busy_minutes", "Controller busy time", "min"}, {"smart_predict_failure", "SMART failure prediction", ""},
				})
				summary := string(status.State)
				for _, sensor := range evidence.HardwareSensors(ds, row, now, 60*time.Second) {
					if !sensor.Reason.Valid() {
						details = append(details, hardwareMetricLabel(sensor.Metric)+"  "+formatHardwareSensor(sensor)+"  [PV17]")
						if sensor.Metric == "storage.temperature" {
							summary += " · " + formatHardwareSensor(sensor)
						}
					}
				}
				cards = append(cards, hardwareSection{title: "Disk · " + name, summary: summary, details: details})
			case "PV13":
				switch row.Values["kind"] {
				case "bios", "board":
					boards++
					firmware = appendHardwareFields(firmware, row, []hardwareField{
						{"manufacturer", row.Values["kind"] + " manufacturer", ""}, {"version_or_product", row.Values["kind"] + " version or model", ""},
						{"release_date", "BIOS release date", ""},
					})
				case "memory_slot", "memory_device":
					details := appendHardwareFields(nil, row, []hardwareField{{"device_locator", "DIMM slot", ""},
						{"capacity_bytes", "Capacity", "bytes"}, {"configured_megatransfers_per_second", "Configured rate", "MT/s"}})
					if row.Values["populated"] == "false" {
						details = append(details, "Empty slot")
					}
					cards[2].details = append(cards[2].details, details...)
				}
			case "PV10":
				if now.Sub(ds.Observed) <= 60*time.Second && len(devices) < 32 {
					if state := evidence.AssessHardware(ds, row, now, 60*time.Second); state.State == evidence.HardwareObservation {
						devices = append(devices, row.Entity+" · "+state.Text)
						update(state)
					}
				}
			case "PV05-failures":
				if category := row.Values["classification"]; (category == "hardware_error_report" || category == "display_recovery") && len(events) < 32 {
					events = append(events, row.Values["occurred_at"]+" · "+strings.ReplaceAll(category, "_", " "))
				}
			}
		}
	}
	if disks == 0 {
		cards = append(cards, hardwareSection{title: "Storage", summary: fmt.Sprintf("%d mounted volumes · Physical health unavailable", len(s.Volumes))})
	}
	cards = append(cards, hardwareSection{title: "Motherboard & firmware", summary: fmt.Sprintf("%d SMBIOS records", boards), details: firmware})
	if len(events) != 0 {
		update(evidence.HardwareAssessment{State: evidence.HardwareObservation})
	}
	cards = append(cards, hardwareSection{title: "Devices & hardware events",
		summary: fmt.Sprintf("%d device status and %d event observations", len(devices), len(events)), details: append(devices, events...)})
	for _, datasets := range [2][]evidence.DiagnosticDataset{m.hardware.fast, m.hardware.inventory} {
		for _, ds := range datasets {
			state := hardwareReason(ds.Reason)
			overview = append(overview, fmt.Sprintf("%s  %s · %d rows", ds.Provider, state, len(ds.Rows)))
		}
	}
	if health == evidence.HardwareInsufficient && s.CPU.Usage.Value != nil && s.Memory.Usage.Value != nil {
		overview = append(overview, "CPU and memory utilization are available.")
	}
	cards[0].summary = string(health)
	cards[0].details = overview
	return cards
}

func (m model) hardwareCharts() []string {
	key := m.hardware.detailKey
	width := min(112, m.layout().width)
	if key == "cpu" && m.history != nil {
		return append(m.graphChart(graph{cpuHistory, "CPU utilization", m.snapshot.CPU.Usage}, width, 3), m.activityDetails()...)
	}
	samples := m.hardware.history[key]
	if len(samples) == 0 {
		return nil
	}
	var rows []string
	for _, metric := range []struct {
		title, unit string
		max         float64
		value       func(hardwarePoint) (reading, string)
	}{
		{"GPU busy or WDDM engine peak", "%", 100, func(p hardwarePoint) (reading, string) { return p.busy, p.busyProvider }},
		{"GPU temperature", "°C", 120, func(p hardwarePoint) (reading, string) { return p.temp, p.tempProvider }},
	} {
		last := samples[len(samples)-1]
		_, provider := metric.value(last)
		if provider == "" {
			continue
		}
		plot := buildPlot(max(1, width-2), 3, m.unicodeGraphs(), last.at, m.historyWindow(), 2*hardwarePeriod,
			metric.max, len(samples), func(age int) (time.Time, reading) {
				point := samples[len(samples)-1-age]
				value, source := metric.value(point)
				return point.at, reading{value.value, value.valid && source == provider}
			})
		if plot.seen {
			rows = append(rows, fmt.Sprintf("%s · last %ds · 0–%.0f %s [%s]", metric.title, m.historyWindow()/time.Second, metric.max, metric.unit, provider))
			for y := range plot.height {
				rows = append(rows, m.glyph("│", "|")+plot.row(y))
			}
		}
	}
	return rows
}
