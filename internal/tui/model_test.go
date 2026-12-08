// SPDX-License-Identifier: GPL-3.0-only

package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"nacht/internal/app"
	"nacht/internal/config"
	"nacht/internal/control"
	"nacht/internal/processes"
	"nacht/internal/telemetry"
)

func fixture() model {
	m := newModel(context.Background(), &app.App{Settings: config.Defaults(), Version: "0.1.0"}, "")
	now := time.Now()
	m.snapshot = telemetry.Snapshot{
		CollectedAt: now, Host: telemetry.Host{Hostname: "fixture", Version: "Test", OS: "Test OS"},
		CPU:    telemetry.EmptyCPU(now, errors.New("collector error")),
		Memory: telemetry.EmptyMemory(now, nil),
		Issues: map[string]string{"cpu": "collector error", "gpu": "unavailable"},
	}
	return m
}

func TestResponsiveViews(t *testing.T) {
	m := fixture()
	m.processes = make([]processes.Entry, 1000)
	for i := range m.processes {
		m.processes[i] = processes.Entry{PID: int32(i + 100), Name: fmt.Sprintf("Long process %d 磁盘", i)}
	}
	m.issues[services] = "permission denied: an exceptionally long service manager response"
	for _, d := range []struct{ width, height int }{{80, 24}, {120, 40}, {42, 16}, {20, 9}} {
		current, _ := m.Update(tea.WindowSizeMsg{Width: d.width, Height: d.height})
		mv := current.(model)
		for tab := range app.Modules() {
			mv.tab = tab
			view := mv.View()
			if len(strings.Split(view, "\n")) > d.height {
				t.Fatalf("tab=%d dimensions=%v: height overflow\n%s", tab, d, view)
			}
			for _, row := range strings.Split(view, "\n") {
				if ansi.StringWidth(row) > d.width {
					t.Fatalf("tab=%d dimensions=%v: width overflow %q", tab, d, row)
				}
			}
		}
	}
	m.tab = processTable
	m.processes = nil
	if !strings.Contains(m.View(), "No processes") {
		t.Fatal("missing empty process state")
	}
}

func TestConfirmationRequiresExplicitY(t *testing.T) {
	if control.ReadOnly {
		t.Skip("legacy Linux policy")
	}
	m := fixture()
	m.plan = &control.Plan{Target: "123", Operation: control.Force, Process: &processes.Entry{Name: "User application"}}
	current, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if current.(model).plan == nil || cmd != nil {
		t.Fatal("Enter should leave confirmation pending")
	}
	current, cmd = current.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if current.(model).plan != nil || cmd != nil {
		t.Fatal("Esc should only cancel")
	}
	current, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	if cmd == nil || !current.(model).executing {
		t.Fatal("explicit confirmation did not schedule execution")
	}
}

func TestPermissionErrorAndSearch(t *testing.T) {
	m := fixture()
	m.tab = processTable
	m.processes = []processes.Entry{{PID: 3, Name: "editor"}, {PID: 4, Name: "terminal"}}
	current, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	current, _ = current.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("ed")})
	current, _ = current.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if values := current.(model).visibleProcesses(); len(values) != 1 || values[0].Name != "editor" {
		t.Fatalf("filtered=%+v", values)
	}
	current, _ = current.Update(planMsg{err: control.ErrPermission})
	if !strings.Contains(current.View(), "permission denied") {
		t.Fatal("permission denial disappeared")
	}
}

func TestProcessRefreshKeepsCursorAtTopUntilNavigation(t *testing.T) {
	m := fixture()
	m.tab = processTable
	at := time.Now()
	start := at.Add(-time.Hour)
	one := processes.Entry{PID: 20, Started: &start}
	two := processes.Entry{PID: 21, Started: &start}
	m.processes = []processes.Entry{one, two}
	two.CPU = telemetry.Reading(at, "process.cpu", "%", "fixture", 25.0)
	next, _ := m.Update(processMsg{items: []processes.Entry{one, two}})
	id := next.(model).visibleProcesses()[next.(model).cursor].PID
	if id != two.PID {
		t.Fatalf("default selection retained PID %d instead of the highest CPU", id)
	}
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	next, _ = next.Update(processMsg{items: []processes.Entry{one, two}})
	id = next.(model).visibleProcesses()[next.(model).cursor].PID
	if id != two.PID {
		t.Fatalf("explicit selection changed to PID %d", id)
	}
}
