// SPDX-License-Identifier: GPL-3.0-only

package config

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSchemaOneToTwo(t *testing.T) {
	testProfile(t)
	path := filepath.Join(t.TempDir(), "config.toml")
	original, err := os.ReadFile("testdata/windows-020-schema1.toml")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, original, 0600); err != nil {
		t.Fatal(err)
	}
	out := Bootstrap(context.Background(), path)
	if len(out.Warnings) != 0 || out.Settings.SchemaVersion != 2 || !out.Settings.Interface.CompactMode ||
		out.Settings.Interface.Graphs.GlyphMode != "ascii" || out.Settings.Preferences()["gpu.temperature"] != "nvidia-smi" ||
		out.Settings.Scans.Concurrency != 4 {
		t.Fatalf("%+v", out)
	}
	if backup, err := os.ReadFile(path + ".v1.bak"); err != nil || string(backup) != string(original) {
		t.Fatalf("backup=%q err=%v", backup, err)
	}
	if saved, err := os.ReadFile(path); err != nil || !strings.Contains(string(saved), "[future_extension]") {
		t.Fatalf("saved=%q err=%v", saved, err)
	}
}
