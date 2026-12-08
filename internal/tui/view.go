// SPDX-License-Identifier: GPL-3.0-only

package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"
	"nacht/internal/app"
	"nacht/internal/control"
	"nacht/internal/display"
	"nacht/internal/telemetry"
)

func (m model) View() string {
	if m.height < minViewHeight || m.width < minViewWidth {
		return clip("Resize terminal", m.width)
	}
	f := m.layout()
	modules := app.Modules()
	rule := line.Render(strings.Repeat(m.glyph("─", "-"), f.width))
	header := alignEnds(brand.Render("NACHT")+textGap+muted.Render(modules[m.tab].Label), muted.Render("v"+display.Clean(m.app.Version)), f.width)
	rows := make([]string, 0, m.height)
	rows = append(rows, header, m.navigation(f.width), rule)

	var body []string
	var charts panelRange
	offset := m.offset
	switch {
	case m.plan != nil:
		body = m.confirmation()
	case m.help || m.detailTitle != "":
		body = m.detailLines()
		if !m.help && m.tab == system && m.panel == activityPanel {
			charts.end = len(body)
		}
	case m.tab == system:
		dashboard := m.dashboard(f)
		body, charts = dashboard.rows, dashboard.positions[activityPanel]
		offset = m.dashboardOffset
	default:
		body = m.table()
		offset = 0
	}
	start := scrollOffset(offset, len(body), f.body)
	end := min(start+f.body, len(body))
	chartStart := len(rows) + max(0, charts.start-start)
	chartEnd := len(rows) + max(0, min(charts.end, end)-start)
	rows = append(rows, body[start:end]...)
	for range f.body - (end - start) {
		rows = append(rows, "")
	}
	status := m.status(f.width, start, end, len(body))
	if m.hasMessage() {
		if m.height >= 10 {
			rows = append(rows, m.message())
		} else {
			status = m.message()
		}
	}
	rows = append(rows, status, m.hint(f.width, end-start < len(body)))

	paint := painter(surface)
	margin := strings.Repeat(" ", f.margin)
	for i, row := range rows {
		if !m.useUnicode() {
			keepChartGlyphs := m.unicodeGraphs() && (i >= chartStart && i < chartEnd || m.tab == hardwareTab && m.detailTitle != "")
			row = asciiRow(row, keepChartGlyphs)
		}
		rows[i] = paint.row(margin+pad(row, f.width), m.width)
	}
	return strings.Join(rows, "\n")
}

func (m model) navigation(width int) string {
	tabs := make([]string, 0, len(app.Modules()))
	active := ""
	modules := app.Modules()
	order := make([]int, len(modules))
	for i := range order {
		order[i] = i
	}
	if control.ReadOnly {
		order = moduleOrder()
	}
	selected := 0
	for index, i := range order {
		module := modules[i]
		label := " " + module.Label + " "
		if i == m.tab {
			selected = index
			active = activeTab.Render("[" + module.Label + "]")
			tabs = append(tabs, active)
		} else {
			tabs = append(tabs, muted.Render(label))
		}
	}
	navigation := strings.Join(tabs, " ")
	if ansi.StringWidth(navigation) > width {
		if control.ReadOnly {
			before := modules[order[(selected+len(order)-1)%len(order)]].Label
			after := modules[order[(selected+1)%len(order)]].Label
			compact := muted.Render(m.glyph("‹", "<")+" "+before) + " " + active + " " + muted.Render(after+" "+m.glyph("›", ">"))
			if ansi.StringWidth(compact) <= width {
				return compact
			}
		}
		return muted.Render(m.glyph("‹", "<")) + " " + active + " " + muted.Render(m.glyph("›", ">"))
	}
	return navigation
}

func (m model) hasMessage() bool {
	return m.plan != nil || m.executing || m.preparing || m.searching || m.notice != "" ||
		m.issues[m.tab] != "" || m.configWarning != ""
}

func (m model) message() string {
	switch {
	case m.plan != nil:
		return warn.Render("Confirmation required")
	case m.executing:
		return warn.Render("Waiting for the operating system")
	case m.preparing:
		return muted.Render("Checking target identity and permissions")
	case m.searching:
		return m.query.View()
	case m.noticeError && m.notice != "":
		return bad.Render(display.Clean(m.notice))
	case m.notice != "":
		return accent.Render(display.Clean(m.notice))
	case m.issues[m.tab] != "":
		return warn.Render(display.Clean(m.issues[m.tab]))
	default:
		return warn.Render("Startup warning · " + display.Clean(m.configWarning))
	}
}

type health int

const (
	waiting health = iota
	operational
	partial
	unavailable
)

func snapshotHealth(s telemetry.Snapshot) health {
	if s.CollectedAt.IsZero() {
		return waiting
	}
	hasData := s.Host.Hostname != "" || s.Host.OS != "" || s.Host.Kernel != "" ||
		measured(s.CPU.Usage).valid || s.CPU.Model != "" || s.Memory.Total.Value != nil ||
		len(s.GPUs) > 0 || len(s.Sensors) > 0 || len(s.Volumes) > 0
	failed := false
	for _, issue := range s.Issues {
		if issue != "" && issue != telemetry.ErrDisabled.Error() {
			failed = true
			break
		}
	}
	if !hasData {
		return unavailable
	}
	if failed {
		return partial
	}
	return operational
}

func (m model) status(width, start, end, length int) string {
	var state string
	switch snapshotHealth(m.snapshot) {
	case operational:
		state = accent.Render("Operational")
		if width < 22 {
			state = accent.Render("OK")
		}
	case partial:
		state = warn.Render("Partial")
	case unavailable:
		state = bad.Render("Unavailable")
		if width < 22 {
			state = bad.Render("Offline")
		}
	default:
		state = muted.Render("Initializing")
	}
	last := muted.Render("Last update --:--:--")
	if !m.lastSuccessful.IsZero() {
		last = muted.Render("Last update " + m.lastSuccessful.Local().Format(time.TimeOnly))
	}
	refresh := "Auto"
	if m.collecting || m.loading[m.tab] {
		refresh = "Refreshing"
	} else if width >= 62 {
		refresh = fmt.Sprintf("Auto %ds", m.app.Settings.General.RefreshInterval)
	}
	status := state + textGap + last + textGap + muted.Render(refresh)
	if ansi.StringWidth(status) > width {
		timeStamp := "--:--:--"
		if !m.lastSuccessful.IsZero() {
			timeStamp = m.lastSuccessful.Local().Format(time.TimeOnly)
		}
		refresh = m.glyph("↻", "r")
		if !m.collecting && !m.loading[m.tab] {
			refresh = ""
		}
		status = state + " " + muted.Render(timeStamp)
		if refresh != "" {
			status += " " + muted.Render(refresh)
		}
		if ansi.StringWidth(status) > width {
			status = alignEnds(state, muted.Render(timeStamp), width)
		}
	}
	if m.tab == system && len(m.capabilities) > 0 {
		summary := muted.Render(m.capabilitySummary())
		if ansi.StringWidth(status)+ansi.StringWidth(summary)+2 <= width {
			status += textGap + summary
		}
	}
	if end-start < length {
		rangeLabel := muted.Render(fmt.Sprintf("Rows %d–%d/%d", start+1, end, length))
		if ansi.StringWidth(status)+ansi.StringWidth(rangeLabel)+2 <= width {
			status = alignEnds(status, rangeLabel, width)
		}
	}
	return status
}

type binding struct{ key, action string }

func (m model) hint(width int, scrolling bool) string {
	arrows := m.glyph("←/→", "</>")
	vertical := m.glyph("↑/↓", "Up/Dn")
	var keys []binding
	if control.ReadOnly && !m.searching && !m.help && m.detailTitle == "" {
		if bindings := m.intelligenceHints(arrows, vertical); bindings != nil {
			return renderBindings(bindings, width)
		}
	}
	switch {
	case m.plan != nil:
		keys = []binding{{"Y", "Confirm"}, {"N/Esc", "Cancel"}, {vertical, "Review"}}
	case m.preparing || m.executing:
		return muted.Render("Controls resume when the operation completes")
	case m.searching:
		keys = []binding{{"Enter", "Apply"}, {"Esc", "Clear"}}
	case m.help || m.detailTitle != "":
		keys = []binding{{"Esc", "Back"}, {vertical, "Scroll"}}
		if !control.ReadOnly && m.detailProcess != nil {
			keys = append(keys, binding{"x", "Terminate"}, binding{"X", "Force"})
		}
		if !control.ReadOnly && m.detailService != nil {
			keys = append(keys, binding{"s", "Start"}, binding{"x", "Stop"}, binding{"b", "Restart"})
		}
	default:
		keys = []binding{{arrows, "Tabs"}}
		switch m.tab {
		case system:
			keys = append(keys, binding{"Tab", "Focus"}, binding{"Enter", "Details"})
			if control.ReadOnly {
				keys = append(keys, binding{"F5", "Quick"}, binding{"F6", "Full"})
			}
			if scrolling {
				keys = append(keys, binding{vertical, "Scroll"})
			}
		case processTable:
			keys = append(keys, binding{"/", "Search"}, binding{"s", "Sort"}, binding{"f", "Running"}, binding{"Enter", "Details"})
		case storage:
			keys = append(keys, binding{"Enter", "Details"}, binding{"s", "Sort"})
		case diagnostics:
			keys = append(keys, binding{"Enter", "Details"}, binding{"c", "Capabilities / checks"})
		case services:
			keys = append(keys, binding{"Enter", "Inspect"})
			if !control.ReadOnly {
				keys = append(keys, binding{"s", "Start"}, binding{"x", "Stop"}, binding{"b", "Restart"})
			}
		}
		keys = append(keys, binding{"r", "Refresh"}, binding{"?", "Help"}, binding{"q", "Quit"})
	}
	return renderBindings(keys, width)
}

func renderBindings(bindings []binding, width int) string {
	full := make([]string, 0, len(bindings))
	compact := make([]string, 0, len(bindings))
	for _, key := range bindings {
		label := shortcut.Render("[" + key.key + "]")
		full = append(full, label+" "+muted.Render(key.action))
		compact = append(compact, label)
	}
	if row := strings.Join(full, textGap); ansi.StringWidth(row) <= width {
		return row
	}
	for n := len(full) - 1; n >= 0; n-- {
		row := strings.Join(append(append([]string{}, full[:n]...), compact[n:]...), " ")
		if ansi.StringWidth(row) <= width {
			return row
		}
	}
	// Keep trailing controls reachable even in the smallest supported view.
	for len(compact) > 1 && ansi.StringWidth(strings.Join(compact, " ")) > width {
		compact = compact[1:]
	}
	return strings.Join(compact, " ")
}
