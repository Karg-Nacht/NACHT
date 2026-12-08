// SPDX-License-Identifier: GPL-3.0-only

package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"nacht/internal/scan"
)

func TestIntelligenceWorkspacesAndNarrowTerminal(t *testing.T) {
	m := fixture()
	m.tab = diagnostics
	if !strings.Contains(m.View(), "SCAN PROFILES") {
		t.Fatal(m.View())
	}
	m.cursor = 6
	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	if !m.intelligence.picking {
		t.Fatal("custom selection did not open")
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	m = update(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	if m.detailTitle != "Selected scan scope" || len(m.detail) < 3 {
		t.Fatalf("%s %+v", m.detailTitle, m.detail)
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyEsc})
	m = update(m, tea.WindowSizeMsg{Width: 40, Height: 9})
	if lines := strings.Split(m.View(), "\n"); len(lines) != 9 || !strings.Contains(strings.Join(lines, " "), "Toggle") {
		t.Fatal(m.View())
	}
	m.tab, m.cursor, m.width, m.height = securityTab, 0, 90, 25
	m.intelligence.findings = []scan.Finding{{ID: "x", Title: "Test finding", Entity: "Test object", Severity: "high", Confidence: "medium", Category: "file",
		Evidence: []scan.Evidence{{Source: "test source", Value: "test value", ObservedAt: time.Now()}}}}
	if !strings.Contains(m.View(), "Test finding") {
		t.Fatal(m.View())
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	if strings.Contains(m.View(), "Test finding") {
		t.Fatal(m.View())
	}
}
