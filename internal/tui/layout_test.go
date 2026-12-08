// SPDX-License-Identifier: GPL-3.0-only

package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"nacht/internal/processes"
	"nacht/internal/telemetry"
)

func TestLayoutModesUseTerminalCells(t *testing.T) {
	m := fixture()
	at := time.Now()
	for i := range 12 {
		m = update(m, snapshotMsg(dashboardSnapshot(at.Add(time.Duration(i)*time.Second), 2)))
	}
	priorActivity := 0
	for _, tc := range []struct {
		w, h    int
		mode    layoutMode
		columns int
	}{
		{80, 24, compactLayout, 2}, {100, 30, compactLayout, 2}, {120, 40, standardLayout, 2},
		{160, 50, expandedLayout, 3}, {200, 60, expandedLayout, 3}, {240, 65, expandedLayout, 3},
	} {
		m = update(m, tea.WindowSizeMsg{Width: tc.w, Height: tc.h})
		f := m.layout()
		if f.mode != tc.mode || f.columns != tc.columns || f.width < tc.w-6 {
			t.Fatalf("%dx%d produced %+v", tc.w, tc.h, f)
		}
		assertFrame(t, m.View(), tc.w, tc.h)
		board := m.dashboard(f)
		if free := f.body - len(board.rows); free > 1 {
			t.Fatalf("%dx%d left %d useful rows empty", tc.w, tc.h, free)
		}
		if group := (board.positions[cpuPanel].start == board.positions[gpuPanel].start); group != (tc.columns == 3) {
			t.Fatalf("unexpected hardware grouping at %dx%d", tc.w, tc.h)
		}
		activity := board.positions[activityPanel]
		if height := activity.end - activity.start; height <= priorActivity {
			t.Fatalf("expected activity to grow at %dx%d, had %d after %d", tc.w, tc.h, height, priorActivity)
		} else {
			priorActivity = height
		}
		for _, row := range board.rows {
			if got := ansi.StringWidth(row); got > f.width {
				t.Fatalf("dashboard row width %d exceeds %d", got, f.width)
			}
		}
	}

	for _, size := range []tea.WindowSizeMsg{{Width: 240, Height: 18}, {Width: 50, Height: 40}, {Width: 20, Height: 8}} {
		m = update(m, size)
		if f := m.layout(); f.mode != compactLayout || (size.Width < twoColumnsAt && f.columns != 1) {
			t.Fatalf("small terminal selected %+v", f)
		}
		assertFrame(t, m.View(), size.Width, size.Height)
	}
	m = update(m, tea.WindowSizeMsg{Width: 12, Height: 5})
	if view := m.View(); ansi.StringWidth(view) > 12 || !strings.Contains(view, "Resize") {
		t.Fatalf("tiny terminal should ask to resize: %q", view)
	}
}

func TestLayoutOverridesAndExpandedData(t *testing.T) {
	m := fixture()
	at := time.Now()
	m = update(m, snapshotMsg(dashboardSnapshot(at, 2)))
	m = update(m, tea.WindowSizeMsg{Width: 200, Height: 55})
	m.app.Settings.Interface.Layout = "compact"
	if f := m.layout(); f.mode != compactLayout || f.columns != 2 || f.width != 194 || f.secondary {
		t.Fatalf("compact override produced %+v", f)
	}
	m.app.Settings.Interface.Layout = "standard"
	if f := m.layout(); f.mode != standardLayout || f.columns != 2 || !f.secondary {
		t.Fatalf("standard override produced %+v", f)
	}
	m.app.Settings.Interface.Layout = "expanded"
	m.app.Settings.Interface.Density = "compact"
	if f := m.layout(); f.mode != expandedLayout || f.columns != 3 || f.gap != 0 || f.secondary {
		t.Fatalf("compact density changed column mode: %+v", f)
	}
	if view := ansi.Strip(m.View()); strings.Contains(view, "Top processes") || !strings.Contains(view, "Hardware sensors") {
		t.Fatal("supplemental cards should require data")
	}
	entries := make([]processes.Entry, 1000)
	for i := range entries {
		cpu := telemetry.Reading(at, "cpu", "%", "test", float64(i)/10)
		memory := telemetry.Reading(at, "ram", "B", "test", uint64(1000-i)*1024)
		entries[i] = processes.Entry{PID: int32(i + 1), Name: fmt.Sprintf("worker-%04d", i), CPU: cpu, Memory: memory}
	}
	m = update(m, processMsg{items: entries})
	view := ansi.Strip(m.View())
	for _, name := range []string{"Top processes", "worker-0999", "worker-0000", "Hardware sensors", "840.0 GiB", "1.2 TiB"} {
		if !strings.Contains(view, name) {
			t.Errorf("expanded dashboard missing %q", name)
		}
	}
	m = update(m, tea.WindowSizeMsg{Width: 200, Height: 20})
	if f := m.layout(); f.mode != compactLayout {
		t.Fatalf("short terminal got forced into expanded layout: %+v", f)
	}
	m.tab, m.cursor, m.trackSelection = processTable, 450, true
	wanted := m.visibleProcesses()[m.cursor].PID
	samples := m.history.size
	for _, size := range []tea.WindowSizeMsg{{Width: 240, Height: 65}, {Width: 80, Height: 24}, {Width: 120, Height: 40}} {
		m = update(m, size)
		if m.visibleProcesses()[m.cursor].PID != wanted || m.tab != processTable || m.history.size != samples {
			t.Fatal("resize changed navigation, selection, or history")
		}
		assertFrame(t, m.View(), size.Width, size.Height)
	}
}

func TestUnpopulatedActivityDoesNotStretch(t *testing.T) {
	m := fixture()
	m = update(m, tea.WindowSizeMsg{Width: 240, Height: 65})
	f := m.layout()
	view := m.dashboard(f)
	span := view.positions[activityPanel]
	if span.end-span.start > 5 || strings.Contains(m.View(), "Hardware sensors") {
		t.Fatal("empty charts or supplemental cards were stretched")
	}
}
