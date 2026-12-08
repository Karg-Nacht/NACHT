// SPDX-License-Identifier: GPL-3.0-only

package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"
	"nacht/internal/control"
	"nacht/internal/display"
	"nacht/internal/telemetry"
)

func (m model) confirmation() []string {
	p := m.plan
	body := []string{"", warn.Render(strings.ToUpper(string(p.Operation))), ""}
	body = append(body, lines("Target", p.Target)...)
	if p.Process != nil {
		body = append(body, lines("Process", p.Process.Name, "CPU", display.Number(p.Process.CPU),
			"Memory", display.Bytes(p.Process.Memory), "Owner", p.Process.Owner)...)
	}
	body = append(body, lines("Permission", p.Permission)...)
	body = append(body, "", p.Impact)
	return m.wrap(body)
}

func (m model) wrap(rows []string) []string {
	result := make([]string, 0, len(rows))
	for _, row := range rows {
		result = append(result, strings.Split(ansi.Hardwrap(row, m.layout().width, true), "\n")...)
	}
	return result
}

func (m model) detailLines() []string {
	if m.help {
		rows := []string{"", section("KEYBOARD", ""), "",
			"Left / Right   Switch modules",
			"Up / Down     Move or scroll",
			"Home / End    Jump to first or last row",
			"PgUp / PgDn   Move one page",
			"Tab/Shift+Tab Focus dashboard panel or switch modules",
			"Enter         Inspect selection",
			"Esc           Close detail or clear process search",
			"r             Refresh",
			"q             Quit",
			"",
			"Processes     / search, s sort, f running",
			"Storage       s sort by mount or usage",
			"Diagnostics   c capabilities / checks, r rescan",
		}
		if !control.ReadOnly {
			rows = append(rows, "Processes     x terminate, X force", "Services      s start, x stop, b restart",
				"", "System changes require a separate Y confirmation.")
		}
		if control.ReadOnly {
			rows = append(rows, "Overview      F5 quick check, F6 full audit, F7 security, F8 providers",
				"Diagnostics   d Doctor or scan profiles, Ctrl+C cancel",
				"Reports       e export, f format, v compare",
				"Intelligence  r analyze, l analyze and learn, b baselines, c coverage, s software")
		}
		return m.wrap(rows)
	}
	body := []string{"", section(display.Clean(m.detailTitle), ""), ""}
	if m.tab == system && m.panel == activityPanel && !m.snapshot.CollectedAt.IsZero() {
		body = append(body, m.activityCharts(m.layout().width, m.pageHeight()-6)...)
		body = append(body, "")
	}
	if m.tab == hardwareTab {
		body = append(body, m.hardwareCharts()...)
	}
	for _, text := range m.detail {
		body = append(body, display.Clean(text))
	}
	return m.wrap(body)
}

func (m *model) applyDetail(msg detailMsg) {
	if msg.err != nil {
		m.detail = []string{"Inspection unavailable", "", msg.err.Error()}
		return
	}
	if p := msg.process; p != nil {
		m.detailProcess = &p.Entry
		m.detailTitle = display.Text(p.Name)
		start := display.NA
		if p.Started != nil {
			start = p.Started.Local().Format(time.RFC3339)
		}
		parent, threads := display.NA, display.NA
		if p.ParentPID != nil {
			parent = fmt.Sprint(*p.ParentPID)
		}
		if p.Threads != nil {
			threads = fmt.Sprint(*p.Threads)
		}
		m.detail = lines("PID", fmt.Sprint(p.PID), "Parent PID", parent, "Owner", p.Owner,
			"State", p.Status, "CPU", display.Number(p.CPU), "Memory", display.Bytes(p.Memory),
			"Started", start, "Threads", threads, "Executable", p.Executable)
	}
	if s := msg.service; s != nil {
		m.detailService = s
		m.detailTitle = display.Text(s.Name)
		m.detail = lines("Display name", s.DisplayName, "State", s.Status,
			"Startup type", s.StartType, "PID", fmtCount(uint64(s.PID)))
	}
}

func volumeDetail(v telemetry.Volume) []string {
	return lines("Volume", v.Device, "Physical", v.Physical, "Mount", v.Mount, "Filesystem", v.Type,
		"Capacity", display.Bytes(v.Total), "Used", display.Bytes(v.Used), "Available", display.Bytes(v.Available),
		"Utilization", display.Number(v.Usage), "Collector", v.Usage.Source, "Issue", v.Usage.Error)
}

func (m model) systemDetail() (string, []string) {
	s := m.snapshot
	if s.CollectedAt.IsZero() {
		return "SYSTEM OVERVIEW", []string{"Waiting for system data…"}
	}
	switch m.panel {
	case cpuPanel:
		c := s.CPU
		body := lines("Model", c.Model, "Manufacturer", c.Manufacturer, "Physical cores", fmtCount(uint64(max(0, c.Physical))),
			"Logical CPUs", fmtCount(uint64(max(0, c.Logical))), "Utilization", display.Number(c.Usage),
			"Current clock", display.Number(c.Current), "Maximum clock", display.Number(c.Max), "Package power", display.Number(c.Power))
		if len(c.Load) > 0 {
			load := []string{}
			for _, value := range c.Load {
				load = append(load, display.Number(value))
			}
			body = append(body, lines("Load 1/5/15m", strings.Join(load, " / "))...)
		}
		body = append(body, "", "HARDWARE SENSORS")
		if len(s.Sensors) == 0 {
			body = append(body, "N/A")
		}
		for _, sensor := range s.Sensors {
			body = append(body, lines(sensor.Label, display.Number(sensor.Reading))...)
		}
		for _, id := range []string{"cpu", "temperatures", "fans"} {
			if issue := s.Issues[id]; issue != "" {
				body = append(body, id+" · "+issue)
			}
		}
		body = append(body, "", "LOGICAL CPU UTILIZATION")
		for i, value := range c.PerCore {
			body = append(body, lines(fmt.Sprintf("CPU %d", i), display.Number(value))...)
		}
		return "CPU & SENSORS", append(body, windowsIntelligenceRows(m.latestDiagnostic("hardware.telemetry"), "hardware.telemetry")...)
	case memoryPanel:
		r := s.Memory
		body := lines("Total", display.Bytes(r.Total), "Used", display.Bytes(r.Used), "Available", display.Bytes(r.Available),
			"Cached", display.Bytes(r.Cached), "Utilization", display.Number(r.Usage), "Swap total", display.Bytes(r.SwapTotal),
			"Swap used", display.Bytes(r.SwapUsed), "Swap utilization", display.Number(r.SwapUsage))
		if issue := s.Issues["memory"]; issue != "" {
			body = append(body, "", issue)
		}
		return "MEMORY", append(body, windowsIntelligenceRows(m.latestDiagnostic("hardware.telemetry"), "hardware.telemetry")...)
	case gpuPanel:
		body := []string{}
		for _, g := range s.GPUs {
			body = append(body, display.Text(g.Model))
			body = append(body, lines("Manufacturer", g.Manufacturer, "Driver", g.Driver, "Utilization", display.Number(g.Usage),
				"VRAM total", display.Bytes(g.VRAMTotal), "VRAM used", display.Bytes(g.VRAMUsed), "VRAM available", display.Bytes(g.VRAMFree),
				"Temperature", display.Number(g.Temperature), "Fan", display.Number(g.Fan), "Power", display.Number(g.Power),
				"Core clock", display.Number(g.CoreClock), "Memory clock", display.Number(g.MemoryClock))...)
			body = append(body, "")
		}
		if issue := s.Issues["gpu"]; issue != "" {
			body = append(body, issue)
		}
		if len(body) == 0 {
			body = append(body, "No GPU readings")
		}
		return "GPU", append(body, windowsIntelligenceRows(m.latestDiagnostic("hardware.graphics"), "hardware.graphics")...)
	case storagePanel:
		body := []string{}
		for _, v := range m.volumes() {
			body = append(body, volumeDetail(v)...)
			body = append(body, "")
		}
		if issue := s.Issues["storage"]; issue != "" {
			body = append(body, issue)
		}
		if len(body) == 0 {
			body = append(body, "No mounted volumes")
		}
		return "STORAGE OVERVIEW", body
	case activityPanel:
		return "ACTIVITY HISTORY", m.activityDetails()
	default:
		h := s.Host
		boot := display.NA
		if !h.Boot.IsZero() {
			boot = h.Boot.Local().Format(time.RFC3339)
		}
		body := lines("OS", h.OS, "Version", h.Version, "Kernel", h.Kernel, "Architecture", h.Architecture,
			"Hostname", h.Hostname, "Boot", boot, "Uptime", (time.Duration(h.Uptime) * time.Second).String(),
			"User", h.User, "Processes", fmtCount(h.Processes))
		return "HOST", body
	}
}
