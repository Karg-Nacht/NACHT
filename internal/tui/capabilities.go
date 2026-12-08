// SPDX-License-Identifier: GPL-3.0-only

package tui

import (
	"fmt"
	"time"

	"nacht/internal/core"
	"nacht/internal/display"
)

func (m model) capabilitySummary() string {
	available, partial := 0, 0
	for _, c := range m.capabilities {
		switch c.Status {
		case core.Available:
			available++
		case core.Partial:
			partial++
		}
	}
	return fmt.Sprintf("%d available · %d partial · %d unavailable", available, partial, len(m.capabilities)-available-partial)
}

func (m model) capabilityRows() []string {
	width := max(9, min(33, m.layout().width-24))
	caption := m.capabilitySummary()
	empty := "No capabilities reported."
	if m.discovering {
		caption, empty = "discovering", "Checking local providers…"
	}
	heading := pad("CAPABILITY", width) + " " + pad("STATUS", 12) + " PROVIDER"
	return m.tableWindow("CAPABILITIES", caption, heading, empty, len(m.capabilities), func(i int) string {
		c := m.capabilities[i]
		state, style := string(c.Status), muted
		switch c.Status {
		case core.Available:
			style = accent
		case core.Partial, core.Stale:
			style = warn
		case core.Restricted:
			state, style = "restricted", warn
		}
		return pad(display.Clean(c.Name), width) + " " + style.Render(pad(state, 12)) + " " + display.Text(c.Selected)
	})
}

func (m *model) inspectCapability() {
	if m.cursor >= len(m.capabilities) {
		return
	}
	c := m.capabilities[m.cursor]
	at := display.NA
	if c.Updated != nil {
		at = c.Updated.Local().Format(time.RFC3339)
	}
	m.detailTitle = c.Name
	m.detail = append([]string{c.Description, ""}, lines("Capability", c.ID, "Status", string(c.Status), "Provider", c.Selected, "Last update", at)...)
	if c.Preferred != "" {
		m.detail = append(m.detail, lines("Preferred", c.Preferred)...)
	}
	if c.Reason != "" {
		m.detail = append(m.detail, "", c.Reason)
	}
}
