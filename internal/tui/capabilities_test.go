// SPDX-License-Identifier: GPL-3.0-only

package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"nacht/internal/core"
)

func TestDiagnosticsCapabilityListAndDetails(t *testing.T) {
	m := fixture()
	m.tab = diagnostics
	at := time.Now()
	m = update(m, capabilitiesMsg{{Capability: core.Capability{ID: "gpu.temperature", Name: "GPU temperature", Description: "Per-device temperature"},
		Status: core.Restricted, Updated: &at, Reason: "driver denied access"}})
	m = update(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	if !m.capabilityMode || !strings.Contains(m.View(), "CAPABILITIES") || !strings.Contains(m.View(), "restricted") {
		t.Fatalf("capability table missing:\n%s", m.View())
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	if !strings.Contains(m.View(), "gpu.temperature") || !strings.Contains(m.View(), "driver denied access") ||
		!strings.Contains(m.View(), at.Local().Format(time.RFC3339)) {
		t.Fatalf("capability detail missing:\n%s", m.View())
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyEsc})
	m = update(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	if m.capabilityMode || !strings.Contains(m.View(), "DIAGNOSTICS") {
		t.Fatalf("checks not restored:\n%s", m.View())
	}
}
