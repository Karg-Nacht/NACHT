// SPDX-License-Identifier: GPL-3.0-only

package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	analysisEngine "nacht/internal/intelligence"
)

func TestAnalysisDetailShowsWhyEvidenceIsInsufficient(t *testing.T) {
	m := fixture()
	m.tab, m.width, m.height = analysisTab, 90, 25
	m.intelligence.analysisReport = analysisEngine.Report{ScanID: "local", Health: "Partial health coverage", Results: []analysisEngine.Result{
		{Title: "Candidate restart", Status: "ABSTAIN", Summary: "Cause unresolved", Explanation: "Windows recorded an unexpected restart.",
			Confidence: analysisEngine.Confidence{Level: "insufficient"}, Witnesses: analysisEngine.Witnesses{Missing: []string{"Boot identity"}},
			Alternatives: []string{"Power interruption", "Driver failure"}, Next: "Inspect Event Viewer."},
	}}
	if !strings.Contains(m.View(), "Insufficient") {
		t.Fatal(m.View())
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	for _, want := range []string{"Boot identity", "Power interruption", "Inspect Event Viewer"} {
		if !strings.Contains(strings.Join(m.detail, "\n"), want) {
			t.Fatal(want, m.detail)
		}
	}
}

func TestWave041AnalysisLayoutsAndNavigation(t *testing.T) {
	m := fixture()
	m.tab = analysisTab
	report := analysisEngine.Report{ScanID: "fixture", Health: "Health observations need review", ScanStatus: "PARTIAL", Learning: "saved",
		Window:    analysisEngine.Window{End: time.Date(2026, 12, 6, 13, 30, 0, 0, time.UTC)},
		Baselines: []analysisEngine.BaselineStatus{{State: "insufficient_history"}}}
	for i := 1; i <= 70; i++ {
		status := []string{"FINDING", "WARNING", "OBSERVATION", "ABSTAIN"}[i%4]
		report.Results = append(report.Results, analysisEngine.Result{Status: status, Title: fmt.Sprintf("Diagnostic result %02d", i),
			Entity: analysisEngine.Entity{Kind: "service", ID: "service-fixture"}, Explanation: "Independent observations disagree about the change.",
			Confidence: analysisEngine.Confidence{Level: "insufficient"}, Next: "Check the configured executable.",
			Witnesses: analysisEngine.Witnesses{Supporting: []string{"source fixture"}, Contradicting: []string{"counter fixture"}, Missing: []string{"needed fixture"}}})
	}
	m.intelligence.analysisReport = report
	for _, dims := range [][2]int{{80, 24}, {100, 30}, {120, 40}, {160, 50}, {200, 60}, {80, 24}} {
		m = update(m, tea.WindowSizeMsg{Width: dims[0], Height: dims[1]})
		m = update(m, tea.KeyMsg{Type: tea.KeyEnd})
		view := m.View()
		viewRows := strings.Split(view, "\n")
		if len(viewRows) != dims[1] {
			t.Fatalf("%v screen has %d rows", dims, len(viewRows))
		}
		for i, row := range viewRows {
			if ansi.StringWidth(row) != dims[0] {
				t.Fatalf("%v row %d has width %d", dims, i, ansi.StringWidth(row))
			}
		}
		for _, text := range []string{"[Intelligence]", "Health observations need review", "Findings 17", "Latest analysis", "Baseline", "1 warming up",
			"Diagnostic result 70", "[Enter]", "[?]"} {
			if !strings.Contains(view, text) {
				t.Fatalf("%v is missing %q:\n%s", dims, text, view)
			}
		}
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	for _, text := range []string{"service-fixture", "NEXT DIAGNOSTIC STEP", "SUPPORTS", "CONTRADICTS", "MISSING", "Check the configured executable."} {
		if !strings.Contains(strings.Join(m.detail, "\n"), text) {
			t.Fatalf("missing %q in detail: %v", text, m.detail)
		}
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyEscape})
	if m.detailTitle != "" || m.cursor != 69 {
		t.Fatal("back lost the active result")
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	if !m.help || !strings.Contains(m.View(), "KEYBOARD") {
		t.Fatal("help was unavailable")
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyEscape})
	m = update(m, tea.KeyMsg{Type: tea.KeyShiftTab})
	if m.tab == analysisTab {
		t.Fatal("shift-tab did not change modules")
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyTab})
	if m.tab != analysisTab {
		t.Fatal("tab did not return to Intelligence")
	}
}
