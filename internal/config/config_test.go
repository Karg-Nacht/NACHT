// SPDX-License-Identifier: GPL-3.0-only

package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestLoadPreservesDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	body := "[general]\nrefresh_interval = 3\n[monitoring]\nwindows_sensor_file = 'sensors.json'\n[monitoring.gpu]\nnvidia_smi = false\n"
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil || got.General.RefreshInterval != 3 || got.Monitoring.GPU.NvidiaSMI ||
		got.Interface.Layout != "auto" || got.Interface.Density != "comfortable" ||
		got.Interface.Graphs.GlyphMode != GraphUnicode ||
		!got.Monitoring.GPU.Enabled || !got.General.UseUnicode || !got.Monitoring.CPU ||
		got.Monitoring.SensorFile != filepath.Join(dir, "sensors.json") {
		t.Fatalf("settings=%+v err=%v", got, err)
	}
}

func TestLoadFallback(t *testing.T) {
	for _, contents := range []string{"[general]\nrefresh_interval = 0", "not TOML", "[diagnostics]\nlow_disk_warning_percent = nan", "[interface]\nlayout = 'huge'", "[interface]\ndensity = 'sparse'", "[interface.graphs]\nglyph_mode = 'auto'"} {
		path := filepath.Join(t.TempDir(), "config.toml")
		if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
		got, err := Load(path)
		if err == nil || !strings.Contains(err.Error(), "config.toml") || !reflect.DeepEqual(got, Defaults()) {
			t.Fatalf("settings=%+v err=%v", got, err)
		}
	}
}

func TestLoadLayoutOverrides(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	body := "[interface]\nlayout = 'expanded'\ndensity = 'compact'\n[interface.graphs]\nglyph_mode = 'ascii'\n"
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil || got.Interface.Layout != "expanded" || got.Interface.Density != "compact" || got.Interface.Graphs.GlyphMode != GraphASCII {
		t.Fatalf("interface=%+v err=%v", got.Interface, err)
	}
}
