// SPDX-License-Identifier: GPL-3.0-only

package tui

import (
	"fmt"
	"math"
	"time"

	"nacht/internal/display"
	"nacht/internal/telemetry"
)

const historyLimit = 1024

type reading struct {
	value float64
	valid bool
}

func measured(n telemetry.Number) reading {
	if n.Value != nil && !math.IsNaN(*n.Value) && !math.IsInf(*n.Value, 0) {
		return reading{*n.Value, true}
	}
	return reading{}
}

type seriesID int

const (
	cpuHistory seriesID = iota
	ramHistory
	gpuHistory
	temperatureHistory
	historySeries
)

type sample struct {
	at     time.Time
	values [historySeries]reading
	gpu    string
}

type historyBuffer struct {
	samples    [historyLimit]sample
	next, size int
}

func (h *historyBuffer) record(s telemetry.Snapshot, gpu *telemetry.GPU) {
	if s.CollectedAt.IsZero() || (h.size > 0 && !s.CollectedAt.After(h.sampleAt(0).at)) {
		return
	}
	item := sample{at: s.CollectedAt}
	item.values[cpuHistory] = measured(s.CPU.Usage)
	item.values[ramHistory] = measured(s.Memory.Usage)
	if gpu != nil {
		item.gpu = gpuKey(*gpu)
		item.values[gpuHistory] = measured(gpu.Usage)
		item.values[temperatureHistory] = measured(gpu.Temperature)
	}
	h.samples[h.next] = item
	h.next = (h.next + 1) % historyLimit
	h.size = min(historyLimit, h.size+1)
}

func (h *historyBuffer) at(series seriesID, gpu string, age int) reading {
	return h.sampleAt(age).reading(series, gpu)
}

func (h *historyBuffer) sampleAt(age int) sample {
	return h.samples[(h.next-1-age+historyLimit)%historyLimit]
}

func (item sample) reading(series seriesID, gpu string) reading {
	if series >= gpuHistory && gpu != item.gpu {
		return reading{}
	}
	return item.values[series]
}

type graph struct {
	id      seriesID
	label   string
	current telemetry.Number
}

func (m model) graphs() []graph {
	var usage, temp telemetry.Number
	if gpu := m.primaryGPU(); gpu != nil {
		usage, temp = gpu.Usage, gpu.Temperature
	}
	graphs := []graph{
		{cpuHistory, "CPU load", m.snapshot.CPU.Usage},
		{ramHistory, "RAM usage", m.snapshot.Memory.Usage},
		{gpuHistory, "GPU load", usage},
	}
	hasTemp := measured(temp).valid
	if m.history.size > 0 {
		start := m.history.sampleAt(0).at.Add(-m.historyWindow())
		for age := 0; !hasTemp && age < m.history.size; age++ {
			item := m.history.sampleAt(age)
			if item.at.Before(start) {
				break
			}
			hasTemp = item.reading(temperatureHistory, m.gpuID).valid
		}
	}
	if hasTemp {
		graphs = append(graphs, graph{temperatureHistory, "GPU temp", temp})
	}
	return graphs
}

func number(metric telemetry.Number) string {
	if !measured(metric).valid {
		if metric.Status == telemetry.Disabled {
			return "Disabled"
		}
		return display.NA
	}
	return display.Number(metric)
}

func (m model) historyWindow() time.Duration {
	seconds := m.app.Settings.Interface.HistoryWindowSeconds
	if seconds <= 0 {
		seconds = 60
	}
	return time.Duration(seconds) * time.Second
}

func (m model) activityDetails() []string {
	return []string{
		fmt.Sprintf("Last %ds · newest at right", m.historyWindow()/time.Second),
		"Gaps indicate missing readings.",
	}
}
