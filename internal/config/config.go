// SPDX-License-Identifier: GPL-3.0-only

package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/pelletier/go-toml/v2"
)

const (
	GraphUnicode = "unicode"
	GraphASCII   = "ascii"
)

type Preferences map[string]string

type Settings struct {
	SchemaVersion int               `toml:"schema_version"`
	Scans         *ScanSettings     `toml:"scans,omitempty"`
	Security      *SecuritySettings `toml:"security,omitempty"`
	Reports       *ReportSettings   `toml:"reports,omitempty"`
	Discovery     struct {
		Mode           string `toml:"mode"`
		RescanInterval string `toml:"rescan_interval"`
	} `toml:"discovery"`
	Providers struct {
		FallbackEnabled bool         `toml:"fallback_enabled"`
		Preferred       *Preferences `toml:"preferred,omitempty"`
	} `toml:"providers"`

	General struct {
		Theme           string `toml:"theme"`
		RefreshInterval int    `toml:"refresh_interval"`
		Language        string `toml:"language"`
		UseUnicode      bool   `toml:"use_unicode"`
	} `toml:"general"`
	Monitoring struct {
		StorageSeconds int    `toml:"storage_interval_seconds"`
		ProcessSeconds int    `toml:"process_interval_seconds"`
		HealthSeconds  int    `toml:"provider_health_interval_seconds"`
		CPU            bool   `toml:"cpu"`
		Memory         bool   `toml:"memory"`
		Storage        bool   `toml:"storage"`
		Temperatures   bool   `toml:"temperatures"`
		Fans           bool   `toml:"fans"`
		SensorFile     string `toml:"windows_sensor_file"`
		GPU            struct {
			Enabled   bool `toml:"enabled"`
			Seconds   int  `toml:"interval_seconds"`
			NvidiaSMI bool `toml:"nvidia_smi"`
		} `toml:"gpu"`
	} `toml:"monitoring"`
	Interface struct {
		Layout               string `toml:"layout"`
		Density              string `toml:"density"`
		HistoryWindowSeconds int    `toml:"history_window_seconds"`
		ShowGraphs           bool   `toml:"show_graphs"`
		Graphs               struct {
			GlyphMode string `toml:"glyph_mode"`
		} `toml:"graphs"`
		CompactMode          bool `toml:"compact_mode"`
		ShowSecondaryMetrics bool `toml:"show_secondary_metrics"`
	} `toml:"interface"`
	Diagnostics struct {
		LowDiskWarningPercent float64 `toml:"low_disk_warning_percent"`
		HighCPUPercent        float64 `toml:"high_cpu_percent"`
		HighMemoryPercent     float64 `toml:"high_memory_percent"`
		LowAvailableMemoryMiB int     `toml:"low_available_memory_mib"`
		SustainedSeconds      int     `toml:"sustained_seconds"`
	} `toml:"diagnostics"`
}

func Defaults() Settings {
	var s Settings
	s.SchemaVersion = SchemaVersion
	if runtime.GOOS == "windows" {
		s.Scans = &ScanSettings{Concurrency: 4, HistoryLimit: 100, DefaultProfile: "quick",
			Timeouts: ScanTimeouts{Default: 30, Full: 180, Security: 90}, Performance: Sampling{Seconds: 30}}
		s.Security = &SecuritySettings{Enabled: true, Hash: true, MaxHashMiB: 256, TemporaryPaths: true, NetworkContext: true}
		s.Reports = &ReportSettings{Format: "html", Redact: true}
	}
	s.Discovery.Mode, s.Discovery.RescanInterval = "auto", "15m"
	s.Providers.FallbackEnabled = true
	s.Diagnostics.HighCPUPercent, s.Diagnostics.HighMemoryPercent = 90, 90
	s.Diagnostics.LowAvailableMemoryMiB, s.Diagnostics.SustainedSeconds = 512, 15
	s.General.Theme, s.General.Language = "nacht", "en"
	s.General.RefreshInterval, s.General.UseUnicode = 1, true
	s.Monitoring.CPU, s.Monitoring.Memory, s.Monitoring.Storage = true, true, true
	s.Monitoring.StorageSeconds, s.Monitoring.ProcessSeconds, s.Monitoring.HealthSeconds, s.Monitoring.GPU.Seconds = 10, 3, 45, 3
	s.Monitoring.GPU.Enabled, s.Monitoring.GPU.NvidiaSMI = true, true
	s.Monitoring.Temperatures, s.Monitoring.Fans = true, true
	s.Interface.Layout, s.Interface.Density = "auto", "comfortable"
	s.Interface.HistoryWindowSeconds = 60
	s.Interface.Graphs.GlyphMode = GraphUnicode
	s.Interface.ShowGraphs, s.Interface.ShowSecondaryMetrics = true, true
	s.Diagnostics.LowDiskWarningPercent = 15
	return s
}

func Directory() (string, error) {
	dir, err := os.UserConfigDir()
	if runtime.GOOS == "linux" && (err != nil || !filepath.IsAbs(dir)) {
		if home, homeErr := os.UserHomeDir(); homeErr == nil && filepath.IsAbs(home) {
			dir, err = filepath.Join(home, ".config"), nil
		}
	}
	if err == nil && !filepath.IsAbs(dir) {
		err = errors.New("user configuration directory must be absolute")
	}
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "nacht"), nil
}

func Load(path string) (Settings, error) {
	implicit := path == ""
	if implicit {
		dir, err := Directory()
		if err != nil {
			return Defaults(), err
		}
		path = filepath.Join(dir, "config.toml")
	}
	data, err := os.ReadFile(path)
	if implicit && errors.Is(err, os.ErrNotExist) {
		return Defaults(), nil
	}
	if err != nil {
		return Defaults(), err
	}
	return decode(path, data)
}

func (s Settings) Preferences() Preferences {
	if s.Providers.Preferred == nil {
		return nil
	}
	return *s.Providers.Preferred
}

func (s Settings) StorageInterval() time.Duration {
	return time.Duration(max(1, s.Monitoring.StorageSeconds)) * time.Second
}
func (s Settings) ProcessInterval() time.Duration {
	return time.Duration(max(1, s.Monitoring.ProcessSeconds, s.General.RefreshInterval)) * time.Second
}
func (s Settings) HealthInterval() time.Duration {
	return time.Duration(max(1, s.Monitoring.HealthSeconds)) * time.Second
}
func (s Settings) GPUInterval() time.Duration {
	return time.Duration(max(1, s.Monitoring.GPU.Seconds)) * time.Second
}

func (s Settings) RescanInterval() time.Duration {
	interval, _ := time.ParseDuration(s.Discovery.RescanInterval)
	return interval
}

func decode(path string, data []byte) (Settings, error) {
	s := Defaults()
	s.SchemaVersion = 0
	if err := toml.Unmarshal(data, &s); err != nil {
		return Defaults(), fmt.Errorf("%s: %w", path, err)
	}
	if s.SchemaVersion < 0 || s.SchemaVersion > SchemaVersion {
		return Defaults(), fmt.Errorf("%s: unsupported schema_version %d", path, s.SchemaVersion)
	}
	if runtime.GOOS == "windows" {
		if err := s.validateIntelligence(); err != nil {
			return Defaults(), fmt.Errorf("%s: %w", path, err)
		}
	}
	if s.Discovery.Mode != "auto" || s.RescanInterval() < time.Minute || s.RescanInterval() > 24*time.Hour {
		return Defaults(), fmt.Errorf("%s: discovery mode must be auto and rescan_interval must be 1m–24h", path)
	}
	for _, threshold := range []float64{s.Diagnostics.HighCPUPercent, s.Diagnostics.HighMemoryPercent} {
		if !(threshold >= 5 && threshold <= 100) {
			return Defaults(), fmt.Errorf("%s: resource thresholds must be 5–100 percent", path)
		}
	}
	if s.Diagnostics.SustainedSeconds < 2 || s.Diagnostics.SustainedSeconds > 600 || s.Diagnostics.LowAvailableMemoryMiB < 0 || s.Diagnostics.LowAvailableMemoryMiB > 1048576 {
		return Defaults(), fmt.Errorf("%s: invalid resource diagnostics limits", path)
	}
	for _, interval := range []int{s.Monitoring.StorageSeconds, s.Monitoring.ProcessSeconds, s.Monitoring.HealthSeconds, s.Monitoring.GPU.Seconds} {
		if interval < 1 || interval > 300 {
			return Defaults(), fmt.Errorf("%s: monitoring intervals must be 1–300 seconds", path)
		}
	}
	if s.General.RefreshInterval < 1 || s.General.RefreshInterval > 300 {
		return Defaults(), fmt.Errorf("%s: refresh_interval must be 1–300 seconds", path)
	}
	switch s.Interface.Layout {
	case "auto", "compact", "standard", "expanded":
	default:
		return Defaults(), fmt.Errorf("%s: layout must be auto, compact, standard, or expanded", path)
	}
	switch s.Interface.Density {
	case "comfortable", "compact":
	default:
		return Defaults(), fmt.Errorf("%s: density must be comfortable or compact", path)
	}
	switch s.Interface.Graphs.GlyphMode {
	case GraphUnicode, GraphASCII:
	default:
		return Defaults(), fmt.Errorf("%s: interface.graphs.glyph_mode must be unicode or ascii", path)
	}
	if value := s.Interface.HistoryWindowSeconds; value < 1 || value > 600 {
		return Defaults(), fmt.Errorf("%s: history_window_seconds must be 1–600 seconds", path)
	}
	if value := s.Diagnostics.LowDiskWarningPercent; !(value >= 0 && value <= 100) {
		return Defaults(), fmt.Errorf("%s: low_disk_warning_percent must be 0–100", path)
	}
	if s.General.Theme != "nacht" || s.General.Language != "en" {
		return Defaults(), fmt.Errorf("%s: supported theme and language are nacht and en", path)
	}
	if file := s.Monitoring.SensorFile; file != "" && !filepath.IsAbs(file) {
		s.Monitoring.SensorFile = filepath.Join(filepath.Dir(path), file)
	}
	return s, nil
}
