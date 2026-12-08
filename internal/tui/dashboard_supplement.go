// SPDX-License-Identifier: GPL-3.0-only

package tui

import (
	"fmt"

	"nacht/internal/control"
	"nacht/internal/display"
	"nacht/internal/processes"
)

type dashboardCard struct {
	title string
	rows  func(int) []string
}

func (m model) dashboardSupplement() []dashboardCard {
	var cards []dashboardCard
	if control.ReadOnly {
		r := m.intelligence.last
		var rows []string
		findings := r.Findings
		if len(findings) == 0 {
			findings = m.intelligence.findings
		}
		for _, f := range findings[:min(len(findings), 3)] {
			rows = append(rows, findingStyle(f.Severity).Render(display.Clean(f.Title)))
		}
		for _, c := range r.Checks {
			if len(rows) >= 3 {
				break
			}
			if c.Status == "WARNING" || c.Status == "UNAVAILABLE" || c.Status == "TIMEOUT" {
				rows = append(rows, warn.Render(display.Clean(c.Name))+" · "+muted.Render(string(c.Status)))
			}
		}
		if len(rows) != 0 {
			cards = append(cards, dashboardCard{"Recent findings", func(int) []string { return rows }})
		}
	}
	if len(m.resourceLeaders[0])+len(m.resourceLeaders[1]) > 0 {
		cards = append(cards, dashboardCard{"Top processes", m.resourceRows})
	}
	sensors := make([]string, 0, 6)
	count := 0
	for _, sensor := range m.snapshot.Sensors {
		if !measured(sensor.Reading).valid {
			continue
		}
		count++
		if len(sensors) < cap(sensors) {
			sensors = append(sensors, field(display.Text(sensor.Label), number(sensor.Reading)))
		}
	}
	if count > 0 {
		if omitted := count - len(sensors); omitted > 0 {
			sensors = append(sensors, muted.Render(fmt.Sprintf("+%d in CPU details", omitted)))
		}
		cards = append(cards, dashboardCard{"Hardware sensors", func(int) []string { return sensors }})
	}
	return cards
}

func topResources(items []processes.Entry, by processes.Sort) []processes.Entry {
	const limit = 3
	top := make([]processes.Entry, 0, limit+1)
	for _, item := range items {
		position := len(top)
		if by == processes.ByCPU {
			cpu := measured(item.CPU)
			if !cpu.valid {
				continue
			}
			for position > 0 && cpu.value > *top[position-1].CPU.Value {
				position--
			}
		} else {
			if item.Memory.Value == nil {
				continue
			}
			for position > 0 && *item.Memory.Value > *top[position-1].Memory.Value {
				position--
			}
		}
		if position == limit {
			continue
		}
		top = append(top, item)
		copy(top[position+1:], top[position:len(top)-1])
		top[position] = item
		top = top[:min(limit, len(top))]
	}
	return top
}

func (m model) resourceRows(width int) []string {
	widths := columnWidths(width, 2)
	lists := [2][]string{}
	for i, entries := range m.resourceLeaders {
		if len(entries) == 0 {
			continue
		}
		title := "CPU"
		if i == 1 {
			title = "RAM"
		}
		lists[i] = []string{muted.Render(title)}
		limit := widths[i]
		if len(m.resourceLeaders[1-i]) == 0 {
			limit = width
		}
		for _, p := range entries {
			value := number(p.CPU)
			if i == 1 {
				value = display.Bytes(p.Memory)
			}
			lists[i] = append(lists[i], alignEnds(display.Text(p.Name)+" ", metricText.Render(value), limit))
		}
	}
	switch {
	case len(lists[0]) == 0:
		return lists[1]
	case len(lists[1]) == 0:
		return lists[0]
	default:
		return joinColumns(lists[0], lists[1], widths[0])
	}
}

func (m *model) resizeDashboard(previous model, f frame) {
	if m.width < minViewWidth || m.height < minViewHeight {
		return
	}
	if !m.dashboardManual {
		m.revealDashboardFocus()
		return
	}
	if m.dashboardOffset == 0 || m.snapshot.CollectedAt.IsZero() || previous.width < minViewWidth || previous.height < minViewHeight {
		return
	}
	old := previous.dashboard(previous.layout())
	next := m.dashboard(f)
	anchor := cpuPanel
	for id, bounds := range old.positions {
		if bounds.end > 0 && bounds.start <= m.dashboardOffset && bounds.start > old.positions[anchor].start {
			anchor = panelID(id)
		}
	}
	offsetInPanel := m.dashboardOffset - old.positions[anchor].start
	bounds := next.positions[anchor]
	offset := bounds.start + min(offsetInPanel, max(0, bounds.end-bounds.start-1))
	m.dashboardOffset = scrollOffset(offset, len(next.rows), f.body)
}
