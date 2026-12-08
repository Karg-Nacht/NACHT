// SPDX-License-Identifier: GPL-3.0-only

package evidence

import (
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"time"
)

type SensorObservation struct {
	Device     string      `json:"device"`
	Metric     string      `json:"metric"`
	Provider   string      `json:"provider"`
	Scope      string      `json:"scope"`
	Unit       string      `json:"unit"`
	Number     *float64    `json:"number,omitempty"`
	Counter    json.Number `json:"counter,omitempty"`
	Observed   time.Time   `json:"observed_at"`
	DurationMS int64       `json:"duration_ms"`
	Reason     Reason      `json:"missing_reason,omitempty"`
	Status     string      `json:"availability"`
	Freshness  string      `json:"freshness"`
}

type sensorField struct {
	key, metric, unit string
	limit             float64
	exact             bool
}

var hardwareSensorFields = map[string][]sensorField{
	"PV14": {
		{"wddm_temperature_celsius", "gpu.temperature", "°C", 200, false},
		{"wddm_memory_clock_mhz", "gpu.memory_clock", "MHz", 100000, false},
		{"wddm_engine0_clock_mhz", "gpu.engine0_clock", "MHz", 100000, false},
		{"wddm_main_fan_rpm", "gpu.main_fan", "RPM", 100000, false},
		{"wddm_power_percent", "gpu.wddm_power", "%", 1000, false},
	},
	"PV15-nvml": {
		{"temperature_celsius", "gpu.temperature", "°C", 200, false},
		{"gpu_busy_percent", "gpu.busy", "%", 100, false},
		{"power_watts", "gpu.power", "W", 10000, false},
		{"graphics_clock_mhz", "gpu.graphics_clock", "MHz", 100000, false},
		{"memory_clock_mhz", "gpu.memory_clock", "MHz", 100000, false},
		{"intended_fan_percent", "gpu.intended_fan_speed", "%", 1000, false},
		{"enforced_power_limit_watts", "gpu.enforced_power_limit", "W", 10000, false},
		{"performance_state", "gpu.pstate", "P", 15, false},
		{"framebuffer_used_bytes", "gpu.framebuffer_used", "bytes", 0, true},
	},
	"PV17": {
		{"temperature_kelvin", "storage.temperature", "°C", 200, false},
		{"media_errors", "storage.media_errors", "count", 0, true},
		{"error_information_entries", "storage.error_log_entries", "count", 0, true},
		{"power_on_hours", "storage.power_on_time", "hours", 0, true},
		{"percentage_used", "storage.percentage_used", "%", 255, false},
		{"available_spare_percent", "storage.available_spare", "%", 100, false},
	},
}

func HardwareSensors(ds DiagnosticDataset, row DiagnosticRow, now time.Time, maxAge time.Duration) []SensorObservation {
	if ds.Provider == "PV17" && row.Values["kind"] != "disk" ||
		ds.Provider == "PV14" && row.Values["software_adapter"] == "true" {
		return nil
	}
	out := make([]SensorObservation, 0, len(hardwareSensorFields[ds.Provider]))
	for _, field := range hardwareSensorFields[ds.Provider] {
		s := SensorObservation{Device: row.Entity, Metric: field.metric, Unit: field.unit, Scope: ds.Scope,
			Provider: ds.Provider, Observed: ds.Observed, DurationMS: ds.DurationMS}
		value, ok := row.Values[field.key]
		switch {
		case ds.Observed.IsZero() || ds.Observed.After(now) || maxAge > 0 && now.Sub(ds.Observed) > maxAge || ds.Reason == Stale:
			s.Reason = Stale
		case row.Missing[field.key].Valid():
			s.Reason = row.Missing[field.key]
		case !ok:
			s.Reason = row.Reason
			if !s.Reason.Valid() {
				s.Reason = ds.Reason
			}
			if !s.Reason.Valid() {
				s.Reason = Unsupported
			}
		case field.exact:
			if n, ok := HardwareCounter(value); ok {
				s.Counter = json.Number(n.String())
			} else {
				s.Reason = Malformed
			}
		default:
			number, err := strconv.ParseFloat(value, 64)
			minimum := 0.0
			if field.key == "temperature_kelvin" {
				minimum = -100
				number -= 273.15
			}
			if err != nil || math.IsNaN(number) || math.IsInf(number, 0) || number < minimum || number > field.limit {
				s.Reason = Malformed
			} else {
				s.Number = &number
			}
		}
		s.Status, s.Freshness = sensorAvailability(s.Reason)
		out = append(out, s)
	}
	return out
}

func sensorAvailability(reason Reason) (string, string) {
	switch reason {
	case "":
		return "AVAILABLE", "current"
	case Stale:
		return "STALE", "stale"
	case Restricted:
		return "PERMISSION_DENIED", "unknown"
	case ObjectAbsent:
		return "DEVICE_NOT_PRESENT", "unknown"
	case SourceAbsent:
		return "PROVIDER_NOT_INSTALLED", "unknown"
	case Unsupported:
		return "UNSUPPORTED", "unknown"
	case NotApplicable:
		return "NOT_APPLICABLE", "unknown"
	case Partial:
		return "PARTIAL", "unknown"
	case Malformed, Transient, Timeout:
		return "PROVIDER_ERROR", "unknown"
	default:
		return "UNAVAILABLE", "unknown"
	}
}

func HardwareCounter(value string) (*big.Int, bool) {
	if value == "" || len(value) > 39 {
		return nil, false
	}
	for _, c := range value {
		if c < '0' || c > '9' {
			return nil, false
		}
	}
	n, ok := new(big.Int).SetString(value, 10)
	return n, ok && n.BitLen() <= 128
}

type HardwareHealth string

const (
	HardwareNormal       HardwareHealth = "NORMAL"
	HardwareObservation  HardwareHealth = "OBSERVATION"
	HardwareWarning      HardwareHealth = "WARNING"
	HardwareCritical     HardwareHealth = "CRITICAL"
	HardwareInsufficient HardwareHealth = "INSUFFICIENT_DATA"
)

type HardwareAssessment struct {
	State  HardwareHealth
	Text   string
	Fields []string
}

// AssessHardware evaluates measurements and their native thresholds from one
// device and one collection. It does not infer a temperature threshold.
func AssessHardware(ds DiagnosticDataset, row DiagnosticRow, now time.Time, maxAge time.Duration) HardwareAssessment {
	missing := HardwareAssessment{HardwareInsufficient, "Health evidence unavailable", nil}
	if ds.Observed.IsZero() || ds.Observed.After(now) || now.Sub(ds.Observed) > maxAge || ds.Reason == Stale {
		return missing
	}
	switch ds.Provider {
	case "PV17":
		return diskAssessment(row, missing)
	case "PV14":
		temp, tok := hardwareUnsignedOrDecimal(row, "wddm_temperature_celsius")
		limit, lok := hardwareUnsignedOrDecimal(row, "wddm_temperature_warning_celsius")
		if tok && lok && temp > 0 && limit > 0 && temp <= 200 && limit <= 200 {
			if temp >= limit {
				return HardwareAssessment{HardwareWarning, "WDDM temperature meets the driver's thermal threshold", []string{"wddm_temperature_celsius", "wddm_temperature_warning_celsius"}}
			}
			return HardwareAssessment{HardwareObservation, "WDDM temperature below driver threshold", []string{"wddm_temperature_celsius", "wddm_temperature_warning_celsius"}}
		}
	case "PV10":
		if row.Values["present"] == "true" {
			if code, ok := hardwareUnsignedOrDecimal(row, "problem_code"); ok && code > 0 {
				return HardwareAssessment{HardwareObservation, fmt.Sprintf("Windows reports device problem code %.0f", code), []string{"present", "problem_code"}}
			}
		}
	}
	return missing
}

func diskAssessment(row DiagnosticRow, missing HardwareAssessment) HardwareAssessment {
	bits, err := strconv.ParseUint(row.Values["nvme_critical_warning_bits"], 0, 8)
	spare, sok := hardwareUnsignedOrDecimal(row, "available_spare_percent")
	spareLimit, slok := hardwareUnsignedOrDecimal(row, "available_spare_threshold_percent")
	temp, tok := hardwareKelvin(row, "temperature_kelvin")
	warm, wok := hardwareKelvin(row, "warning_temperature_kelvin")
	critical, cok := hardwareKelvin(row, "critical_temperature_kelvin")
	switch {
	case row.Values["smart_predict_failure"] == "true" && !row.Missing["smart_predict_failure"].Valid():
		return HardwareAssessment{HardwareWarning, "The storage driver reports SMART failure prediction", []string{"smart_predict_failure"}}
	case row.Values["smart_predict_failure"] == "false" && !row.Missing["smart_predict_failure"].Valid():
		return HardwareAssessment{HardwareObservation, "The storage driver reports no SMART failure prediction", []string{"smart_predict_failure"}}
	case err != nil || row.Missing["nvme_critical_warning_bits"].Valid():
		return missing
	case bits&0x08 != 0:
		return HardwareAssessment{HardwareCritical, "NVMe reports media in read-only mode", []string{"nvme_critical_warning_bits"}}
	case tok && cok && temp >= critical:
		return HardwareAssessment{HardwareCritical, "NVMe composite temperature meets the controller's critical threshold", []string{"temperature_kelvin", "critical_temperature_kelvin"}}
	case bits&0x3f != 0:
		return HardwareAssessment{HardwareWarning, "NVMe SMART/Health reports active warning flags", []string{"nvme_critical_warning_bits"}}
	case sok && slok && spare <= 100 && spareLimit <= 100 && spare < spareLimit:
		return HardwareAssessment{HardwareWarning, "NVMe available spare is below its reported threshold", []string{"available_spare_percent", "available_spare_threshold_percent"}}
	case tok && wok && temp > 0 && warm > 0 && temp >= warm:
		return HardwareAssessment{HardwareWarning, "NVMe composite temperature meets the controller's warning threshold", []string{"temperature_kelvin", "warning_temperature_kelvin"}}
	case bits != 0:
		return HardwareAssessment{HardwareObservation, "NVMe reports warning bits outside the current decoder", []string{"nvme_critical_warning_bits"}}
	default:
		if count, ok := HardwareCounter(row.Values["media_errors"]); ok {
			if count.Sign() > 0 {
				return HardwareAssessment{HardwareObservation, "NVMe reports lifetime media errors", []string{"media_errors"}}
			}
			if tok && wok && sok && slok && temp > 0 && warm > 0 && spare <= 100 && spareLimit <= 100 {
				return HardwareAssessment{HardwareNormal, "Observed NVMe SMART/Health fields are within reported limits", []string{"nvme_critical_warning_bits", "temperature_kelvin", "warning_temperature_kelvin", "media_errors"}}
			}
		}
		return HardwareAssessment{HardwareObservation, "NVMe reported no active SMART/Health warning flags", []string{"nvme_critical_warning_bits"}}
	}
}

func hardwareKelvin(row DiagnosticRow, key string) (float64, bool) {
	value, valid := hardwareUnsignedOrDecimal(row, key)
	// Reject corruption and sentinel values before comparing temperature limits.
	return value, valid && value >= 173.15 && value <= 473.15
}

func hardwareUnsignedOrDecimal(row DiagnosticRow, key string) (float64, bool) {
	if row.Missing[key].Valid() {
		return 0, false
	}
	n, err := strconv.ParseFloat(row.Values[key], 64)
	return n, err == nil && n >= 0 && !math.IsInf(n, 0)
}
