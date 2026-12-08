// SPDX-License-Identifier: GPL-3.0-only

package tui

import (
	"math"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"nacht/internal/config"
	"nacht/internal/telemetry"
)

func TestHistoryBoundedAcrossMissingSamplesAndGPUChanges(t *testing.T) {
	at := time.Now()
	m := fixture()
	for i := range historyLimit + 12 {
		s := dashboardSnapshot(at.Add(time.Duration(i)*time.Second), 0)
		*s.CPU.Usage.Value = float64(i)
		if i%2 == 1 {
			s.Memory.Usage = telemetry.Number{}
		}
		m = update(m, snapshotMsg(s))
	}
	h := m.history
	if h.size != historyLimit || h.at(cpuHistory, "", historyLimit-1).value != 12 {
		t.Fatalf("ring size/oldest value: %d / %v", h.size, h.at(cpuHistory, "", historyLimit-1))
	}
	if h.at(ramHistory, "", 0).valid || !h.at(ramHistory, "", 1).valid {
		t.Fatal("missing RAM samples must remain gaps")
	}

	previous := dashboardSnapshot(at.Add(time.Duration(historyLimit+12)*time.Second), 0)
	alternate := previous.GPUs[0]
	alternate.ID = "device-b"
	alternate.Usage = telemetry.Reading(at, "gpu", "%", "test", 90.0)
	previous.GPUs = append([]telemetry.GPU{alternate}, previous.GPUs...)
	m = update(m, snapshotMsg(previous))
	if m.gpuID != "device-a" || h.at(gpuHistory, m.gpuID, 0).value != 36 {
		t.Fatal("enumeration order changed the tracked adapter")
	}
	previous.CollectedAt = previous.CollectedAt.Add(time.Second)
	previous.GPUs = []telemetry.GPU{alternate}
	previous.GPUs[0].Temperature = telemetry.Number{}
	m = update(m, snapshotMsg(previous))
	if m.gpuID != "device-b" || h.at(gpuHistory, m.gpuID, 0).value != 90 || h.at(gpuHistory, m.gpuID, 1).valid {
		t.Fatal("history crossed between GPU devices")
	}
	if got := len(m.graphs()); got != 3 {
		t.Fatalf("unsupported temperature must be omitted, got %d graphs", got)
	}
	previous.CollectedAt = previous.CollectedAt.Add(time.Second)
	previous.GPUs = nil
	m = update(m, snapshotMsg(previous))
	if h.at(gpuHistory, m.gpuID, 0).valid || !h.at(gpuHistory, m.gpuID, 1).valid {
		t.Fatal("missing GPU should create a gap")
	}
}

func TestGraphRenderingAndASCII(t *testing.T) {
	at := time.Now()
	for _, shape := range []struct {
		name   string
		values []float64
	}{
		{"empty", nil},
		{"single", []float64{38}},
		{"flat", []float64{50, 50, 50, 50}},
		{"rising", []float64{0, 25, 50, 75, 100}},
		{"falling", []float64{100, 75, 50, 25, 0}},
		{"spike", []float64{0, 0, 150, 0, 0}},
		{"alternating", []float64{-2, 100, -2, 100}},
	} {
		t.Run(shape.name, func(t *testing.T) {
			for _, unicode := range []bool{true, false} {
				m := fixture()
				if !unicode {
					m.app.Settings.Interface.Graphs.GlyphMode = config.GraphASCII
				}
				m.app.Settings.Interface.HistoryWindowSeconds = 5
				for i, cpu := range shape.values {
					ts := at.Add(time.Duration(i) * time.Second)
					s := dashboardSnapshot(ts, 0)
					s.CPU.Usage = telemetry.Reading(ts, "cpu", "%", "test", cpu)
					m.history.record(s, nil)
				}
				plot := m.plotHistory(cpuHistory, 21, 5)
				occupied := 0
				for y := range plot.height {
					row := plot.row(y)
					if ansi.StringWidth(row) != 21 {
						t.Fatalf("plot width changed: %q", row)
					}
					for _, r := range ansi.Strip(row) {
						if r == ' ' {
							continue
						}
						occupied++
						if (unicode && r != '■') || (!unicode && r != '#') {
							t.Fatalf("unexpected chart character %q", r)
						}
					}
				}
				if shape.name == "empty" {
					if plot.seen || occupied != 0 {
						t.Fatal("empty history drew samples")
					}
					continue
				}
				last := shape.values[len(shape.values)-1]
				subRows := 1
				if unicode {
					subRows = 4
				}
				y := int(math.Round((1-max(0, min(1, last/100)))*float64(5*subRows-1))) / subRows
				row := ansi.Strip(plot.row(y))
				if plot.cells[(y+1)*plot.width-1] != latestCell {
					t.Fatalf("newest sample missing at expected height %d: %q", y, row)
				}
				if shape.name == "single" && occupied != 1 || shape.name == "flat" && occupied > plot.width {
					t.Fatalf("unexpected filled area: %d cells", occupied)
				}
			}
		})
	}
}

func TestTimedHistoryShowsGapsAndUsesConfiguredWindow(t *testing.T) {
	at := time.Now()
	m := fixture()
	m.app.Settings.Interface.HistoryWindowSeconds = 10
	m.app.Settings.General.RefreshInterval = 2
	m.app.Settings.Interface.Graphs.GlyphMode = config.GraphASCII
	for _, sec := range []int{0, 3, 5, 6, 8, 10} {
		stamp := at.Add(time.Duration(sec) * time.Second)
		s := dashboardSnapshot(stamp, 0)
		s.CPU.Usage = telemetry.Reading(stamp, "cpu", "%", "test", 50.0)
		if sec == 5 {
			s.CPU.Usage = telemetry.Number{}
		}
		m.history.record(s, &s.GPUs[0])
		m.history.record(s, &s.GPUs[0])
	}
	if m.history.size != 6 || !m.history.sampleAt(0).at.Equal(at.Add(10*time.Second)) {
		t.Fatal("history did not retain unique timestamps")
	}
	if got := m.plotHistory(cpuHistory, 11, 3).row(1); ansi.Strip(got) != "####  #####" {
		t.Fatalf("expected actual time positions and missing gap, got %q", got)
	}
	m.gpuID = "device-a"
	if got := m.plotHistory(temperatureHistory, 11, 3).row(1); ansi.Strip(got) != "###########" {
		t.Fatalf("constant temperature should draw a flat line, got %q", got)
	}
	m.app.Settings.Interface.HistoryWindowSeconds = 2
	if got := m.plotHistory(cpuHistory, 11, 3).row(1); ansi.Strip(got) != "###########" {
		t.Fatalf("expected only the last two seconds, got %q", got)
	}
}

func TestSquareProjectionKeepsNewestAccent(t *testing.T) {
	plot := linePlot{width: 2, height: 2, cells: make([]plotCell, 4), unicode: true}
	plot.mark(dot{0, 0}, historyCell)
	plot.mark(dot{3, 3}, latestCell)
	plot.connect(dot{2, 0}, dot{3, 3})
	if got, want := plot.row(0), meterTrack.Render("■")+accent.Render("■"); got != want {
		t.Fatalf("got %q, want historical and latest styles %q", got, want)
	}
	if plot.cells[1] != latestCell || ansi.Strip(plot.row(1)) != "  " {
		t.Fatal("connecting samples changed the accent or filled an empty row")
	}
}

func TestMissingNewestSampleHasNoAccent(t *testing.T) {
	m := fixture()
	at := time.Now()
	snapshot := dashboardSnapshot(at, 0)
	m.history.record(snapshot, nil)
	snapshot.CollectedAt = at.Add(time.Second)
	snapshot.CPU.Usage = telemetry.Number{}
	m.history.record(snapshot, nil)
	plot := m.plotHistory(cpuHistory, 61, 8)
	if !plot.seen {
		t.Fatal("available history disappeared")
	}
	for row := range plot.height {
		if plot.cells[(row+1)*plot.width-1] != blankCell {
			t.Fatal("missing newest sample was drawn")
		}
	}
	for _, cell := range plot.cells {
		if cell == latestCell {
			t.Fatal("a historical sample was highlighted as the latest")
		}
	}
}

func TestTerminalUnicodeDetection(t *testing.T) {
	cases := []struct {
		name                      string
		enabled, native, expected bool
		env                       map[string]string
	}{
		{"disabled", false, true, false, nil},
		{"windows console", true, true, true, nil},
		{"windows terminal", true, false, true, map[string]string{"WT_SESSION": "test"}},
		{"UTF-8 locale", true, false, true, map[string]string{"LANG": "en_US.UTF-8", "TERM": "xterm"}},
		{"explicit C locale", true, true, false, map[string]string{"LC_ALL": "C", "LANG": "en_US.UTF-8"}},
		{"dumb terminal", true, true, false, map[string]string{"TERM": "dumb", "LANG": "C.UTF-8"}},
		{"linux virtual console", true, false, false, map[string]string{"TERM": "linux", "LANG": "C.UTF-8"}},
		{"unknown", true, false, false, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := unicodeForTerminal(tc.enabled, func(name string) string { return tc.env[name] }, func() bool { return tc.native })
			if got != tc.expected {
				t.Fatalf("Unicode detection = %v, want %v", got, tc.expected)
			}
		})
	}
}

func TestGraphGlyphModeInView(t *testing.T) {
	m := fixture()
	// The platform may report ASCII, and the user may request ASCII
	// chrome. Graphs still use their own explicit setting.
	m.unicode = false
	m.app.Settings.General.UseUnicode = false
	m = update(m, tea.WindowSizeMsg{Width: 120, Height: 40})
	at := time.Now()
	for i := range 3 {
		m = update(m, snapshotMsg(dashboardSnapshot(at.Add(time.Duration(i)*time.Second), 2)))
	}
	check := func(view, axis, sample, unwanted string) {
		t.Helper()
		found := false
		for _, row := range strings.Split(ansi.Strip(view), "\n") {
			row = strings.TrimSpace(row)
			if strings.HasPrefix(row, axis) && strings.Contains(row, sample) {
				found = true
				if strings.Contains(row, unwanted) {
					t.Fatalf("mixed graph glyphs: %q", row)
				}
			}
		}
		if !found {
			t.Fatalf("no %q samples survived View", sample)
		}
	}
	check(m.View(), "│", "■", "#")
	m.panel, m.detailTitle = activityPanel, "Activity history"
	check(m.View(), "│", "■", "#")
	m.detailTitle = ""
	m.app.Settings.Interface.Graphs.GlyphMode = config.GraphASCII
	m.app.Settings.General.UseUnicode, m.unicode = true, true
	check(m.View(), "|", "#", "■")
	if strings.Contains(m.View(), "■") {
		t.Fatal("Unicode square emitted in explicit ASCII graph mode")
	}
}
