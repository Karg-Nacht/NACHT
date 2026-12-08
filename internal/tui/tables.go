// SPDX-License-Identifier: GPL-3.0-only

package tui

import (
	"fmt"

	"nacht/internal/app"
	"nacht/internal/control"
	"nacht/internal/display"
)

func (m model) table() []string {
	if control.ReadOnly {
		if rows, ok := m.intelligenceRows(); ok {
			return rows
		}
	}
	switch m.tab {
	case processTable:
		return m.processRows()
	case storage:
		return m.volumeRows()
	case diagnostics:
		if m.capabilityMode {
			return m.capabilityRows()
		}
		return m.checkRows()
	default:
		return m.serviceRows()
	}
}

func (m model) tableWindow(title, caption, heading, empty string, length int, row func(int) string) []string {
	if length == 0 {
		if m.loading[m.tab] || (m.tab == storage && m.snapshot.CollectedAt.IsZero()) {
			empty = "Loading…"
		} else if m.issues[m.tab] != "" {
			empty = "Data unavailable. Press r to retry."
		}
		return []string{section(title, caption), muted.Render(empty)}
	}
	height := m.pageHeight()
	var rows []string
	if height >= 2 {
		rows = append(rows, section(title, caption))
	}
	if height >= 4 {
		rows = append(rows, "  "+muted.Render(heading))
	}
	selected, start, end := m.selectionRows(max(1, height-3), length, row)
	rows = append(rows, selected...)
	if height >= 3 {
		rows = append(rows, muted.Render(fmt.Sprintf("  %d–%d of %d", start+1, end, length)))
	}
	return rows
}

func (m model) selectionRows(available, length int, row func(int) string) ([]string, int, int) {
	cursor := min(m.cursor, length-1)
	start := min(max(0, cursor-available/2), max(0, length-available))
	end := min(length, start+available)
	rows := make([]string, 0, end-start)
	for i := start; i < end; i++ {
		content := row(i)
		if i == cursor {
			content = focus.Render(m.glyph("›", ">")+" ") + content
		} else {
			content = "  " + content
		}
		rows = append(rows, content)
	}
	return rows, start, end
}

func (m model) processRows() []string {
	entries := m.visibleProcesses()
	caption := "by " + string(m.sort)
	if m.runningOnly {
		caption += " · running"
	}
	if query := m.query.Value(); query != "" {
		caption += " · /" + display.Clean(query)
	}
	f := m.layout()
	width := f.width
	nameWidth := max(5, min(32, width-28))
	if f.mode == expandedLayout {
		nameWidth = min(72, width-89)
	}
	withStatus := width-nameWidth >= 44
	withOwner := width-nameWidth >= 65
	withTime := width-nameWidth >= 80
	format := func(pid, name, cpu, memory, status, owner, start string) string {
		text := pad(pid, 8) + pad(name, nameWidth) + " " + pad(cpu, 9) + pad(memory, 11)
		if withStatus {
			text += pad(status, 13)
		}
		if withOwner {
			text += pad(owner, 21)
		}
		if withTime {
			text += start
		}
		return text
	}
	head := format("PID", "PROCESS", "CPU", "RAM", "STATE", "OWNER", "START TIME")
	return m.tableWindow("PROCESSES", caption, head, "No processes match the current filters.", len(entries), func(i int) string {
		p := entries[i]
		start := display.NA
		if p.Started != nil {
			start = p.Started.Local().Format("Jan 02 15:04:05")
		}
		return format(fmt.Sprint(p.PID), display.Text(p.Name), display.Number(p.CPU), display.Bytes(p.Memory),
			display.Text(p.Status), display.Text(p.Owner), start)
	})
}

func (m model) volumeRows() []string {
	entries := m.volumes()
	caption := "by mount"
	if m.byUsage {
		caption = "by usage"
	}
	width := m.layout().width
	mountWidth := max(5, min(28, width-32))
	expanded := width >= mountWidth+50
	format := func(mount, fs, used, available, capacity, flag, device string) string {
		left := pad(mount, mountWidth) + " " + pad(used, 8) + pad(available, 11)
		if expanded {
			left += pad(capacity, 11) + pad(fs, 10)
		}
		return left + pad(flag, 6) + device
	}
	return m.tableWindow("STORAGE", caption, format("MOUNT", "FS", "USED", "AVAILABLE", "TOTAL", "", "DEVICE"),
		"No mounted volumes to display.", len(entries), func(i int) string {
			v := entries[i]
			flag := ""
			if m.lowDisk(v) {
				flag = "LOW"
			}
			return format(display.Text(v.Mount), display.Text(v.Type), display.Number(v.Usage),
				display.Bytes(v.Available), display.Bytes(v.Total), flag, display.Text(v.Device))
		})
}

func (m model) checkRows() []string {
	nameWidth := max(6, min(30, m.layout().width-17))
	heading := pad("STATUS", 14) + pad("CHECK", nameWidth) + " EVIDENCE"
	return m.tableWindow("DIAGNOSTICS", "read-only checks", heading, "No diagnostic results yet.", len(m.checks), func(i int) string {
		c := m.checks[i]
		status := muted
		switch c.Status {
		case app.OK:
			status = accent
		case app.Warning:
			status = warn
		case app.Error:
			status = bad
		}
		return status.Render(pad(c.Status, 14)) + pad(display.Text(c.Name), nameWidth) + " " + display.Text(c.Evidence)
	})
}

func (m model) serviceRows() []string {
	nameWidth := max(5, min(40, m.layout().width-20))
	caption := "system service manager"
	format := func(name, state, description string) string {
		return pad(name, nameWidth) + " " + pad(state, 20) + description
	}
	return m.tableWindow("SERVICES", caption, format("SERVICE", "STATE", "DESCRIPTION"), "No services reported.",
		len(m.services), func(i int) string {
			s := m.services[i]
			return format(display.Text(s.Name), display.Text(s.Status), display.Text(s.DisplayName))
		})
}

func lines(values ...string) []string {
	var out []string
	for i := 0; i+1 < len(values); i += 2 {
		out = append(out, pad(values[i], 16)+" "+display.Text(values[i+1]))
	}
	return out
}
