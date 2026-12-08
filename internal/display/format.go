// SPDX-License-Identifier: GPL-3.0-only

package display

import (
	"fmt"
	"strings"
	"unicode"

	"nacht/internal/telemetry"
)

const NA = "N/A"

func Clean(value string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return ' '
		}
		return r
	}, value)
}

func Text(value string) string {
	if strings.TrimSpace(value) == "" {
		return NA
	}
	return Clean(value)
}

func Number(m telemetry.Number) string {
	if m.Value == nil {
		return NA
	}
	if m.Unit == "" || m.Unit == "load" {
		return fmt.Sprintf("%.1f", *m.Value)
	}
	if m.Unit == "%" {
		return fmt.Sprintf("%.1f%%", *m.Value)
	}
	return fmt.Sprintf("%.1f %s", *m.Value, m.Unit)
}

func Bytes(m telemetry.Bytes) string {
	if m.Value == nil {
		return NA
	}
	if *m.Value < 1024 {
		return fmt.Sprintf("%d B", *m.Value)
	}
	value := float64(*m.Value)
	for _, unit := range []string{"KiB", "MiB", "GiB", "TiB", "PiB", "EiB"} {
		value /= 1024
		if value < 1024 || unit == "EiB" {
			return fmt.Sprintf("%.1f %s", value, unit)
		}
	}
	return NA
}
