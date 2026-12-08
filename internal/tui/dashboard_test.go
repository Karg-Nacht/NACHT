// SPDX-License-Identifier: GPL-3.0-only

package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"nacht/internal/app"
	"nacht/internal/telemetry"
)

func dashboardSnapshot(at time.Time, volumes int) telemetry.Snapshot {
	number := func(unit string, value float64) telemetry.Number {
		return telemetry.Reading(at, "metric", unit, "test", value)
	}
	capacity := func(gib uint64) telemetry.Bytes {
		return telemetry.Reading(at, "capacity", "B", "test", gib<<30)
	}
	s := telemetry.Snapshot{
		CollectedAt: at,
		Host: telemetry.Host{Hostname: "workstation", OS: "Linux", Version: "6.14",
			Kernel: "6.14.4", Architecture: "x86_64", Uptime: 5042, Processes: 227},
		CPU: telemetry.CPU{Model: "AMD Ryzen 7 9800X3D 8-Core Processor", Physical: 8, Logical: 16,
			Usage: number("%", 21.3), Current: number("MHz", 4700)},
		Memory: telemetry.Memory{Total: capacity(32), Used: capacity(14), Available: capacity(18),
			Cached: capacity(4), Usage: number("%", 43.8)},
		GPUs: []telemetry.GPU{{ID: "device-a", Model: "NVIDIA GeForce RTX 4070 Ti", Usage: number("%", 36.0),
			VRAMUsed: capacity(4), VRAMTotal: capacity(12), Temperature: number("°C", 54.0), Power: number("W", 123.6),
			CoreClock: number("MHz", 2550), MemoryClock: number("MHz", 2625)}},
		Sensors: []telemetry.Sensor{
			{ID: "drive", Label: "NVMe Composite", Reading: number("°C", 71)},
			{ID: "package", Label: "k10temp Tdie", Reading: number("°C", 52)},
		},
	}
	for i := range volumes {
		s.Volumes = append(s.Volumes, telemetry.Volume{Mount: fmt.Sprintf("/mnt/volume-%02d", i+1),
			Type: "ext4", Usage: number("%", 30.0), Total: capacity(1200), Available: capacity(840)})
	}
	return s
}

func update(m model, msg tea.Msg) model {
	updated, _ := m.Update(msg)
	return updated.(model)
}

func TestDashboardResponsiveTelemetry(t *testing.T) {
	m := fixture()
	at := time.Date(2026, 12, 4, 17, 0, 0, 0, time.Local)
	for i := range 12 {
		s := dashboardSnapshot(at.Add(time.Duration(i)*time.Second), 2)
		*s.CPU.Usage.Value += float64(i * 4)
		m = update(m, snapshotMsg(s))
	}
	for _, size := range []struct{ width, height int }{{80, 24}, {100, 30}, {120, 40}, {160, 50}, {52, 23}} {
		t.Run(fmt.Sprintf("%dx%d", size.width, size.height), func(t *testing.T) {
			resized := update(m, tea.WindowSizeMsg{Width: size.width, Height: size.height})
			for tab := range app.Modules() {
				resized.tab = tab
				assertFrame(t, resized.View(), size.width, size.height)
			}
			resized.tab = system
			text := ansi.Strip(resized.View())
			for _, expected := range []string{"65.3%", "43.8%", "18.0 GiB", "RTX 4070 Ti", "52.0 °C", "Last update 17:00:11"} {
				if !strings.Contains(text, expected) {
					t.Errorf("missing %q\n%s", expected, text)
				}
			}
			if size.width >= 120 && (!strings.Contains(text, "0–100%") || !strings.Contains(text, "0–120 °C")) {
				t.Error("expanded activity should show the utilization and temperature axes")
			}
			if size.width >= 80 {
				for _, expected := range []string{"GPU temp", "/mnt/volume-02", "workstation", "Operational"} {
					if !strings.Contains(text, expected) {
						t.Errorf("overview missing %q\n%s", expected, text)
					}
				}
			}
		})
	}
}

func assertFrame(t *testing.T, view string, width, height int) {
	t.Helper()
	rows := strings.Split(view, "\n")
	if len(rows) != height {
		t.Fatalf("got %d rows, want %d", len(rows), height)
	}
	for _, row := range rows {
		if w := ansi.StringWidth(row); w != width {
			t.Fatalf("got %d columns, want %d in %q", w, width, row)
		}
	}
}

func TestDashboardFocusScrollAndStorageDetail(t *testing.T) {
	m := update(fixture(), snapshotMsg(dashboardSnapshot(time.Now(), 37)))
	m = update(m, tea.WindowSizeMsg{Width: 42, Height: 14})
	for _, want := range []panelID{memoryPanel, gpuPanel, storagePanel, activityPanel, hostPanel, cpuPanel} {
		m = update(m, tea.KeyMsg{Type: tea.KeyTab})
		v := m.dashboard(m.layout())
		start := v.positions[want].start
		if m.panel != want || start < m.dashboardOffset || start >= m.dashboardOffset+m.pageHeight() {
			t.Fatalf("panel %d should be in view, panel=%d offset=%d start=%d", want, m.panel, m.dashboardOffset, start)
		}
	}
	for range 3 {
		m = update(m, tea.KeyMsg{Type: tea.KeyTab})
	}
	if !strings.Contains(ansi.Strip(m.View()), "/mnt/volume-01") {
		t.Fatal("storage focus should reveal first volume")
	}
	found := map[string]bool{}
	for range 30 {
		view := ansi.Strip(m.View())
		for i := range 37 {
			name := fmt.Sprintf("/mnt/volume-%02d", i+1)
			found[name] = found[name] || strings.Contains(view, name)
		}
		m = update(m, tea.KeyMsg{Type: tea.KeyPgDown})
	}
	for name, visible := range found {
		if !visible {
			t.Errorf("%s is unreachable by scrolling", name)
		}
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	if !strings.Contains(strings.Join(m.detail, "\n"), "/mnt/volume-37") {
		t.Fatal("storage detail lost the last volume")
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyEsc})
	m = update(m, tea.KeyMsg{Type: tea.KeyTab})
	m = update(m, tea.WindowSizeMsg{Width: 100, Height: 30})
	if !strings.Contains(ansi.Strip(m.View()), "› Activity history") {
		t.Fatal("activity focus was hidden after resize")
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	if !strings.Contains(ansi.Strip(m.View()), "ACTIVITY HISTORY") {
		t.Fatal("Enter should inspect the focused activity panel")
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyEsc})
	m.app.Settings.Interface.ShowGraphs = false
	m = update(m, tea.KeyMsg{Type: tea.KeyShiftTab})
	m = update(m, tea.KeyMsg{Type: tea.KeyTab})
	if m.panel != hostPanel || strings.Contains(ansi.Strip(m.View()), "Activity history") {
		t.Fatal("hidden activity panel is still reachable")
	}
}

func TestDashboardStatusLastSuccessfulSample(t *testing.T) {
	at := time.Date(2026, 12, 4, 10, 0, 0, 0, time.Local)
	m := fixture()
	success := dashboardSnapshot(at, 0)
	success.Issues = map[string]string{"gpu": telemetry.ErrDisabled.Error()}
	m = update(m, snapshotMsg(success))
	failAt := at.Add(time.Minute)
	m = update(m, snapshotMsg(telemetry.Snapshot{CollectedAt: failAt,
		Issues: map[string]string{"host": "timeout", "cpu": "timeout"}}))
	text := ansi.Strip(m.View())
	if !strings.Contains(text, "Unavailable") || !strings.Contains(text, "Last update 10:00:00") {
		t.Fatalf("failed sampling replaced the last successful timestamp\n%s", text)
	}
	success.CollectedAt = failAt
	success.Issues["gpu"] = "driver unavailable"
	m = update(m, snapshotMsg(success))
	m = update(m, tick{})
	text = ansi.Strip(m.View())
	if !strings.Contains(text, "Partial") || !strings.Contains(text, "Last update 10:01:00") || !strings.Contains(text, "Refreshing") {
		t.Fatalf("partial sample and refresh status missing\n%s", text)
	}
}
