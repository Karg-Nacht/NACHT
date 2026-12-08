// SPDX-License-Identifier: GPL-3.0-only

package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestWindows020Contract(t *testing.T) {
	isolatedProfile(t)
	run := func(want int, arguments ...string) ([]byte, string) {
		t.Helper()
		var out, diag bytes.Buffer
		if code := Run(context.Background(), arguments, &out, &diag, "0.2.0"); code != want {
			t.Fatalf("%v: exit %d, want %d, stderr %q", arguments, code, want, diag.String())
		}
		return out.Bytes(), diag.String()
	}
	golden := func(name string) []byte {
		t.Helper()
		p, err := os.ReadFile(filepath.Join("testdata", "windows-020", name))
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	out, _ := run(0, "scan", "checks")
	if strings.TrimSpace(string(out)) != strings.TrimSpace(strings.ReplaceAll(string(golden("checks.txt")), "\r\n", "\n")) {
		t.Fatalf("check metadata or budgets changed: %s", out)
	}
	for _, profile := range []string{"quick", "full", "security", "performance", "network", "startup", "custom"} {
		args := []string{"scan", profile, "--plan", "--json"}
		if profile == "custom" {
			args = append(args, "--checks", "startup,storage", "--include", "integrity.component")
		}
		out, _ := run(0, args...)
		var got, expected any
		if json.Unmarshal(out, &got) != nil || json.Unmarshal(golden(profile+".json"), &expected) != nil || !reflect.DeepEqual(got, expected) {
			t.Fatalf("profile scope or default JSON contract changed for %s", profile)
		}
	}
	for _, args := range [][]string{
		{"scan", "quick", "extra"}, {"scan", "custom", "--plan"}, {"scan", "quick", "--checks", "startup"},
		{"scan", "custom", "--checks", "never-registered"}, {"scan", "quick", "--include", "startup"},
		{"scan", "performance", "--duration", "10ms"}, {"security", "findings", "--severity", "invalid"},
		{"reports", "show", "invalid-id"}, {"reports", "compare", "invalid-id"},
	} {
		out, diag := run(1, args...)
		if len(out) != 0 || diag == "" {
			t.Fatalf("invalid input %v: stdout %q, stderr %q", args, out, diag)
		}
	}
	for _, args := range [][]string{{"reports", "list", "--json"}, {"security", "findings", "--json"}} {
		out, _ := run(0, args...)
		if strings.TrimSpace(string(out)) != "[]" {
			t.Fatalf("empty JSON %v: %s", args, out)
		}
	}
	run(0, "security", "rules", "--json")
	run(0, "security", "status", "--json")
	disabled := filepath.Join(t.TempDir(), "disabled.toml")
	if err := os.WriteFile(disabled, []byte("[security]\nenabled=false\n"), 0600); err != nil {
		t.Fatal(err)
	}
	out, _ = run(7, "--config", disabled, "scan", "custom", "--checks", "security.processes", "--json")
	if !bytes.Contains(out, []byte(`"status": "FAILED"`)) {
		t.Fatalf("disabled explicit check did not produce the legacy failed record")
	}
	out, _ = run(6, "--config", disabled, "scan", "custom", "--checks", "system.host,security.processes", "--json")
	if !bytes.Contains(out, []byte(`"status": "PARTIAL"`)) {
		t.Fatalf("mixed check results did not produce the legacy partial record")
	}
	bad := filepath.Join(t.TempDir(), "invalid.toml")
	if err := os.WriteFile(bad, []byte("[scans\n"), 0600); err != nil {
		t.Fatal(err)
	}
	out, diag := run(0, "--config", bad, "scan", "--plan", "--json")
	if !json.Valid(out) || diag == "" {
		t.Fatalf("invalid config fallback: stdout %q stderr %q", out, diag)
	}
}
