// SPDX-License-Identifier: GPL-3.0-only

package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"nacht/internal/evidence"
)

func BenchmarkHardwareDashboard(b *testing.B) {
	m := fixture()
	m.tab, m.width, m.height = hardwareTab, 160, 50
	now := time.Now()
	devices := evidence.DiagnosticDataset{Provider: "PV17", Observed: now}
	for i := range 100 {
		devices.Rows = append(devices.Rows, evidence.DiagnosticRow{Entity: fmt.Sprint(i), Values: map[string]string{
			"kind": "disk", "model": fmt.Sprintf("Disk %d", i), "nvme_critical_warning_bits": "0x00", "temperature_kelvin": "310",
			"available_spare_percent": "100", "percentage_used": "5", "media_errors": "0",
		}})
	}
	m.hardware.inventory = []evidence.DiagnosticDataset{devices}
	b.ReportAllocs()
	for b.Loop() {
		_ = m.View()
	}
}

func TestWave05HardwareDashboardSizesAndIdentity(t *testing.T) {
	now := time.Now()
	m := fixture()
	m.tab = hardwareTab
	m.snapshot.CPU.Physical, m.snapshot.CPU.Logical = 0, 12
	if !strings.Contains(strings.Join(m.hardwareSections()[1].details, "\n"), "N/A / 12") {
		t.Fatal("missing physical topology hid the available logical CPU count")
	}
	m.snapshot.GPUs = nil
	m.hardware.fast = []evidence.DiagnosticDataset{
		{Provider: "PV14", Observed: now, Rows: []evidence.DiagnosticRow{
			{Entity: "aaa", Values: map[string]string{"description": strings.Repeat("Long ", 36), "vendor_id": "10de", "wddm_temperature_celsius": "41"}},
			{Entity: "bbb", Values: map[string]string{"description": "Integrated", "vendor_id": "8086"}},
			{Entity: "ccc", Values: map[string]string{"description": "Radeon", "vendor_id": "1002"}},
		}},
		{Provider: "PV15-nvml", Observed: now, Rows: []evidence.DiagnosticRow{
			{Entity: "nvml-fixture", Values: map[string]string{"adapter_luid": "aaa", "temperature_celsius": "47", "power_watts": "12"}},
			{Entity: "removed-adapter", Values: map[string]string{"adapter_luid": "not-present", "description": "Unlinked NVIDIA", "temperature_celsius": "63"}},
		}},
	}
	for idx := range 100 {
		if idx == 0 {
			m.hardware.inventory = []evidence.DiagnosticDataset{{Provider: "PV17", Observed: now}}
		}
		m.hardware.inventory[0].Rows = append(m.hardware.inventory[0].Rows, evidence.DiagnosticRow{
			Entity: fmt.Sprint(idx), Values: map[string]string{"kind": "disk", "model": fmt.Sprintf("Drive %d", idx), "nvme_critical_warning_bits": "0x00"},
		})
	}
	gpus := hardwareGPUs([]evidence.DiagnosticDataset{m.hardware.fast[1], m.hardware.fast[0]}, nil, now)
	if len(gpus) != 4 || gpus[0].measurements["gpu.power"].Number == nil ||
		!strings.Contains(strings.Join(gpus[0].details, " "), "47.0") ||
		gpus[1].measurements["gpu.temperature"].Number != nil || gpus[2].id != "ccc" || gpus[3].id != "removed-adapter" {
		t.Fatalf("Unverified or duplicate identity association: %+v", gpus)
	}
	stale := m.hardware.fast[1]
	stale.Observed = now.Add(-13 * time.Second)
	cards := hardwareGPUs([]evidence.DiagnosticDataset{stale, m.hardware.fast[0]}, nil, now)
	if len(cards) != 5 || cards[0].measurements["gpu.power"].Number != nil ||
		!strings.Contains(strings.Join(cards[3].details, " "), "Stale reading") {
		t.Fatal("stale vendor readings should stay separate and unavailable")
	}
	m.hardware.history = map[string][]hardwarePoint{"aaa": {
		{at: now.Add(-16 * time.Second), temp: reading{40, true}, tempProvider: "PV14"},
		{at: now.Add(-8 * time.Second)},
		{at: now, temp: reading{41, true}, tempProvider: "PV14"},
	}}
	for _, size := range [][2]int{{80, 24}, {100, 30}, {120, 40}, {160, 50}, {200, 60}, {80, 24}} {
		m = update(m, tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		for _, cursor := range []int{0, 3, len(m.hardwareSections()) - 3} {
			m.cursor = cursor
			m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
			view := m.View()
			rows := strings.Split(view, "\n")
			if len(rows) != size[1] || m.detailTitle == "" {
				t.Fatalf("Wrong height or empty selection at %v: %s", size, view)
			}
			for _, row := range rows {
				if ansi.StringWidth(row) > size[0] {
					t.Fatalf("Line overflows %v: %q", size, row)
				}
			}
			m = update(m, tea.KeyMsg{Type: tea.KeyEsc})
		}
	}
}
