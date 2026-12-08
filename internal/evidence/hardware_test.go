// SPDX-License-Identifier: GPL-3.0-only

package evidence

import (
	"math"
	"testing"
	"time"
)

func BenchmarkHardwareSensorUpdate(b *testing.B) {
	now := time.Now()
	ds := DiagnosticDataset{Provider: "PV15-nvml", Scope: "NVIDIA telemetry", Observed: now}
	row := DiagnosticRow{Entity: "test-gpu", Values: map[string]string{
		"temperature_celsius": "41", "gpu_busy_percent": "7", "power_watts": "12.5",
		"graphics_clock_mhz": "1200", "memory_clock_mhz": "850", "intended_fan_percent": "0",
		"enforced_power_limit_watts": "130", "performance_state": "8", "framebuffer_used_bytes": "295698432",
	}}
	b.ReportAllocs()
	for b.Loop() {
		_ = HardwareSensors(ds, row, now, time.Second)
	}
}

func TestHardwareMeasurementsKeepExactCountersAndGaps(t *testing.T) {
	now := time.Now()
	ds := DiagnosticDataset{Provider: "PV17", Observed: now, DurationMS: 17}
	row := DiagnosticRow{Entity: "fixture", Values: map[string]string{
		"kind": "disk", "temperature_kelvin": "310", "media_errors": "340282366920938463463374607431768211455",
		"available_spare_percent": "NaN", "percentage_used": "0",
	}, Missing: map[string]Reason{"power_on_hours": Restricted}}
	sensors := HardwareSensors(ds, row, now, time.Second)
	if len(sensors) != 6 || math.Abs(*sensors[0].Number-36.85) > .001 ||
		sensors[1].Counter.String() != row.Values["media_errors"] || sensors[1].DurationMS != 17 ||
		sensors[3].Reason != Restricted || sensors[4].Number == nil || *sensors[4].Number != 0 ||
		sensors[5].Reason != Malformed {
		t.Fatalf("Unexpected sensor observations: %+v", sensors)
	}
	for _, sensor := range HardwareSensors(ds, row, now.Add(2*time.Second), time.Second) {
		if sensor.Reason != Stale || sensor.Number != nil || sensor.Counter != "" {
			t.Fatalf("Stale value retained: %+v", sensor)
		}
	}
}

func TestHardwareHealthRequiresMatchingThresholds(t *testing.T) {
	now := time.Now()
	ds := DiagnosticDataset{Provider: "PV17", Observed: now}
	for _, tt := range []struct {
		name   string
		values map[string]string
		want   HardwareHealth
	}{
		{"normal scope", map[string]string{"nvme_critical_warning_bits": "0x00", "available_spare_percent": "100",
			"available_spare_threshold_percent": "10", "temperature_kelvin": "312", "warning_temperature_kelvin": "343", "media_errors": "0"}, HardwareNormal},
		{"warning", map[string]string{"nvme_critical_warning_bits": "0x04"}, HardwareWarning},
		{"read only", map[string]string{"nvme_critical_warning_bits": "0x08"}, HardwareCritical},
		{"temperature", map[string]string{"nvme_critical_warning_bits": "0x02", "temperature_kelvin": "355", "critical_temperature_kelvin": "354"}, HardwareCritical},
		{"no threshold", map[string]string{"nvme_critical_warning_bits": "0x00", "temperature_kelvin": "355"}, HardwareObservation},
		{"sata unsupported", nil, HardwareInsufficient},
		{"sata observed", map[string]string{"smart_predict_failure": "false"}, HardwareObservation},
		{"sata warning", map[string]string{"smart_predict_failure": "true"}, HardwareWarning},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := AssessHardware(ds, DiagnosticRow{Values: tt.values}, now, time.Second)
			if got.State != tt.want || tt.want != HardwareInsufficient && len(got.Fields) == 0 {
				t.Fatalf("Health = %+v, want %s", got, tt.want)
			}
		})
	}
}
