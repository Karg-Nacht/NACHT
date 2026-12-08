// SPDX-License-Identifier: GPL-3.0-only

package telemetry

import (
	"math"
	"strings"
)

var sensorLabelSeparators = strings.NewReplacer("_", " ", "-", " ")

// Only recognized CPU package/control sensors qualify for the summary.
// Other thermal readings remain individually labeled in CPU details.
func CPUTemperature(sensors []Sensor) Number {
	var result Number
	best := 0
	for _, s := range sensors {
		if s.Reading.Unit != "°C" || s.Reading.Value == nil || math.IsNaN(*s.Reading.Value) || math.IsInf(*s.Reading.Value, 0) {
			continue
		}
		label := sensorLabelSeparators.Replace(strings.ToLower(s.Label))
		rank := 0
		switch {
		case strings.EqualFold(s.ID, "cpu.package"), strings.HasPrefix(label, "cpu package"),
			strings.HasPrefix(label, "coretemp package"):
			rank = 3
		case strings.HasPrefix(label, "k10temp tdie"), strings.HasPrefix(label, "zenpower tdie"),
			strings.HasPrefix(label, "cpu thermal"):
			rank = 2
		case strings.HasPrefix(label, "k10temp tctl"), strings.HasPrefix(label, "zenpower tctl"):
			rank = 1
		}
		if rank > best || (rank > 0 && rank == best && *s.Reading.Value > *result.Value) {
			result, best = s.Reading, rank
		}
	}
	return result
}
