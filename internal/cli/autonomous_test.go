// SPDX-License-Identifier: GPL-3.0-only

package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"nacht/internal/app"
	"nacht/internal/config"
	"nacht/internal/core"
)

func isolatedProfile(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if runtime.GOOS == "windows" {
		t.Setenv("APPDATA", dir)
		t.Setenv("LOCALAPPDATA", filepath.Join(dir, "local"))
	} else {
		t.Setenv("HOME", dir)
		t.Setenv("XDG_CONFIG_HOME", dir)
		t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
		t.Setenv("XDG_CACHE_HOME", filepath.Join(dir, "cache"))
	}
	return filepath.Join(dir, "nacht", "config.toml")
}

func TestAutonomousCommandsWithPartialDiscovery(t *testing.T) {
	path := isolatedProfile(t)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("[monitoring.gpu]\nnvidia_smi = false\n"), 0600); err != nil {
		t.Fatal(err)
	}
	run := func(code int, args ...string) []byte {
		t.Helper()
		var out, stderr bytes.Buffer
		if got := Run(context.Background(), args, &out, &stderr, "test"); got != code {
			t.Fatalf("args %v: code %d, stdout=%s stderr=%s", args, got, &out, &stderr)
		}
		return out.Bytes()
	}
	var cap core.Assessment
	body := run(0, "capabilities", "inspect", "gpu.temperature", "--json")
	if err := json.Unmarshal(body, &cap); err != nil || cap.ID != "gpu.temperature" || cap.Status != core.Disabled {
		t.Fatalf("capability=%s err=%v", body, err)
	}
	run(0, "providers", "prefer", "gpu.temperature", "nvidia-smi")
	body = run(0, "capabilities", "rescan", "--json")
	var capabilities []core.Assessment
	if err := json.Unmarshal(body, &capabilities); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, assessment := range capabilities {
		if assessment.ID == "gpu.temperature" {
			found = assessment.Preferred == "nvidia-smi" && assessment.Selected == ""
		}
	}
	if !found {
		t.Fatal("unavailable manual preference was rewritten or lost")
	}
	run(0, "providers", "reset", "gpu.temperature")
	run(1, "providers", "prefer", "memory.total", "nvidia-smi")
	var providers []core.Health
	if err := json.Unmarshal(run(0, "providers", "status", "--json"), &providers); err != nil || len(providers) < 5 {
		t.Fatalf("providers=%+v err=%v", providers, err)
	}
	var overview app.Overview
	if err := json.Unmarshal(run(0, "system", "--json"), &overview); err != nil || overview.Platform == "" || len(overview.Capabilities) == 0 {
		t.Fatalf("overview=%+v err=%v", overview, err)
	}
}

func TestFirstRunAndMalformedConfigKeepJSONClean(t *testing.T) {
	path := isolatedProfile(t)
	var out, stderr bytes.Buffer
	if code := Run(context.Background(), []string{"status", "--json"}, &out, &stderr, "test"); code != 0 || !json.Valid(out.Bytes()) {
		t.Fatalf("no-config startup code=%d stdout=%s stderr=%s", code, &out, &stderr)
	}
	if body, err := os.ReadFile(path); err != nil || !strings.Contains(string(body), fmt.Sprint("schema_version = ", config.SchemaVersion)) {
		t.Fatalf("default config=%q err=%v", body, err)
	}
	corrupt := []byte("[general\n")
	if err := os.WriteFile(path, corrupt, 0600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	stderr.Reset()
	if code := Run(context.Background(), []string{"capabilities", "--json"}, &out, &stderr, "test"); code != 0 ||
		!json.Valid(out.Bytes()) || !strings.Contains(stderr.String(), "Startup warning") {
		t.Fatalf("malformed startup code=%d stdout=%s stderr=%s", code, &out, &stderr)
	}
	if body, err := os.ReadFile(path); err != nil || !bytes.Equal(body, corrupt) {
		t.Fatalf("config contents changed: %q err=%v", body, err)
	}
}
