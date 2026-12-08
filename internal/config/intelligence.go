// SPDX-License-Identifier: GPL-3.0-only

package config

import (
	"errors"
	"slices"
)

type ScanSettings struct {
	Concurrency    int          `toml:"max_concurrency"`
	HistoryLimit   int          `toml:"history_limit"`
	DefaultProfile string       `toml:"default_profile"`
	Timeouts       ScanTimeouts `toml:"timeouts"`
	Performance    Sampling     `toml:"performance"`
}

type ScanTimeouts struct {
	Default  int `toml:"default_seconds"`
	Full     int `toml:"full_audit_seconds"`
	Security int `toml:"security_seconds"`
}

type Sampling struct {
	Seconds int `toml:"sampling_seconds"`
}

type SecuritySettings struct {
	Enabled        bool `toml:"enabled"`
	Hash           bool `toml:"hash_relevant_executables"`
	MaxHashMiB     int  `toml:"max_hash_file_size_mib"`
	TemporaryPaths bool `toml:"inspect_temporary_paths"`
	NetworkContext bool `toml:"include_network_context"`
}

type ReportSettings struct {
	Format string `toml:"default_format"`
	Redact bool   `toml:"redact_sensitive_data"`
}

func (s Settings) validateIntelligence() error {
	c := s.Scans
	if c.Concurrency < 1 || c.Concurrency > 16 || c.HistoryLimit < 1 || c.HistoryLimit > 250 {
		return errors.New("scan concurrency must be 1–16 and history limit 1–250")
	}
	for _, seconds := range []int{c.Timeouts.Default, c.Timeouts.Full, c.Timeouts.Security, c.Performance.Seconds} {
		if seconds < 1 || seconds > 600 {
			return errors.New("scan timings must be 1–600 seconds")
		}
	}
	if !slices.Contains([]string{"quick", "full", "security", "performance", "network", "startup"}, c.DefaultProfile) {
		return errors.New("unsupported default scan profile")
	}
	if s.Security.MaxHashMiB < 1 || s.Security.MaxHashMiB > 1024 {
		return errors.New("executable hash size limit must be 1–1024 MiB")
	}
	if !slices.Contains([]string{"html", "json", "markdown", "txt"}, s.Reports.Format) {
		return errors.New("report format must be html, json, markdown, or txt")
	}
	return nil
}
