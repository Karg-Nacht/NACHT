// SPDX-License-Identifier: GPL-3.0-only

package config

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"testing"
)

func testProfile(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if runtime.GOOS == "windows" {
		t.Setenv("APPDATA", filepath.Join(dir, "roaming"))
		t.Setenv("LOCALAPPDATA", filepath.Join(dir, "local"))
	} else {
		t.Setenv("HOME", dir)
		t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "settings"))
		t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
		t.Setenv("XDG_CACHE_HOME", filepath.Join(dir, "cache"))
	}
	return dir
}

func TestBootstrapCreatesOnceAndUsesPerUserPaths(t *testing.T) {
	dir := testProfile(t)
	ctx := context.Background()
	var group sync.WaitGroup
	for range 4 {
		group.Add(1)
		go func() {
			defer group.Done()
			if result := Bootstrap(ctx, ""); len(result.Warnings) > 0 {
				t.Errorf("bootstrap: %v", result.Warnings)
			}
		}()
	}
	group.Wait()
	startup := Bootstrap(ctx, "")
	if startup.Settings.SchemaVersion != SchemaVersion || startup.Settings.Discovery.Mode != "auto" {
		t.Fatalf("startup settings=%+v", startup.Settings)
	}
	for _, p := range []string{startup.Paths.Config, startup.Paths.State, startup.Paths.Cache, startup.Paths.Logs, startup.Paths.Audit} {
		if rel, err := filepath.Rel(dir, p); err != nil || strings.HasPrefix(rel, "..") {
			t.Fatalf("path %q escaped profile %q", p, dir)
		}
	}
	file, err := os.Stat(startup.Paths.Config)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "linux" && file.Mode().Perm() != 0600 {
		t.Fatalf("permissions %s", file.Mode())
	}
	for _, p := range []string{startup.Paths.State, startup.Paths.Cache, startup.Paths.Logs} {
		if info, err := os.Stat(p); err != nil || !info.IsDir() {
			t.Fatalf("missing user directory %q: %v", p, err)
		}
	}
}

func TestMigrationAndPreferencePreserveUserSettings(t *testing.T) {
	testProfile(t)
	path := filepath.Join(t.TempDir(), "custom.toml")
	legacy := "# keep on migration\n[general]\nrefresh_interval=4\nuse_unicode=false\n[interface]\ncompact_mode=true\n[extension]\nvalue=17\n"
	if err := os.WriteFile(path, []byte(legacy), 0600); err != nil {
		t.Fatal(err)
	}
	result := Bootstrap(context.Background(), path)
	if len(result.Warnings) > 0 || result.Settings.SchemaVersion != SchemaVersion || result.Settings.General.RefreshInterval != 4 ||
		!result.Settings.Interface.CompactMode || result.Settings.General.UseUnicode {
		t.Fatalf("result=%+v", result)
	}
	saved, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(saved), legacy) {
		t.Fatalf("migration=%q err=%v", saved, err)
	}
	original, err := os.ReadFile(path + ".v0.bak")
	if err != nil || string(original) != legacy {
		t.Fatalf("backup=%q err=%v", original, err)
	}
	if err := SavePreference(context.Background(), path, "gpu.temperature", "nvidia-smi"); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(path)
	if err != nil || loaded.Preferences()["gpu.temperature"] != "nvidia-smi" || loaded.General.RefreshInterval != 4 {
		t.Fatalf("load=%+v err=%v", loaded, err)
	}
	if err := SavePreference(context.Background(), path, "gpu.temperature", ""); err != nil {
		t.Fatal(err)
	}
	loaded, err = Load(path)
	if err != nil || len(loaded.Preferences()) != 0 {
		t.Fatalf("reset=%+v err=%v", loaded, err)
	}
	saved, err = os.ReadFile(path)
	if err != nil || !strings.Contains(string(saved), "[extension]") || !strings.Contains(string(saved), "value = 17") {
		t.Fatalf("unknown settings lost: %q err=%v", saved, err)
	}
}

func TestCorruptAndUnwritableBootstrapKeepDefaults(t *testing.T) {
	dir := testProfile(t)
	path := filepath.Join(dir, "invalid.toml")
	corrupt := "[interface\nmissing bracket"
	if err := os.WriteFile(path, []byte(corrupt), 0600); err != nil {
		t.Fatal(err)
	}
	result := Bootstrap(context.Background(), path)
	actual, err := os.ReadFile(path)
	if !reflect.DeepEqual(result.Settings, Defaults()) || len(result.Warnings) == 0 || err != nil || string(actual) != corrupt {
		t.Fatalf("corrupt file changed: %+v %q %v", result, actual, err)
	}
	key := "XDG_CONFIG_HOME"
	if runtime.GOOS == "windows" {
		key = "APPDATA"
	}
	t.Setenv(key, path)
	result = Bootstrap(context.Background(), "")
	if !reflect.DeepEqual(result.Settings, Defaults()) || len(result.Warnings) == 0 {
		t.Fatalf("unwritable storage not reported: %+v", result)
	}
}

func TestLinuxStateAndCacheFallbacks(t *testing.T) {
	home := filepath.Join(t.TempDir(), "home")
	env := map[string]string{"XDG_STATE_HOME": "relative"}
	state, cache := userStorage("linux", func(name string) string { return env[name] }, func() (string, error) { return home, nil })
	if state != filepath.Join(home, ".local", "state", "nacht") || cache != filepath.Join(home, ".cache", "nacht") {
		t.Fatalf("state=%q cache=%q", state, cache)
	}
}
