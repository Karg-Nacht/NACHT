// SPDX-License-Identifier: GPL-3.0-only

package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"nacht/internal/control"
)

func TestCLIRejectsUnconfirmedOrInvalidCommands(t *testing.T) {
	isolatedProfile(t)
	for _, tc := range []struct {
		args []string
		code int
		text string
	}{
		{[]string{"process", "terminate", "99", "--force"}, 2, "--yes"},
		{[]string{"service", "start", "sample"}, 2, "--yes"},
		{[]string{"service", "stop", "sample"}, 2, "--yes"},
		{[]string{"service", "restart", "sample"}, 2, "--yes"},
		{[]string{"service", "restart", "sample", "--yes"}, 2, "--yes"},
		{[]string{"process", "terminate", "99", "--force", "--yes"}, 2, "--yes"},
		{[]string{"process", "inspect", "0"}, 1, "PID must be"},
		{[]string{"processes", "--sort", "random"}, 1, "sort must be"},
		{[]string{"run-shell"}, 1, "unknown command"},
	} {
		if tc.code == 2 && control.ReadOnly {
			tc.code, tc.text = 5, "READ_ONLY_MODE"
		} else if tc.code == 2 && tc.args[len(tc.args)-1] == "--yes" {
			continue
		}
		var out, stderr bytes.Buffer
		if got := Run(context.Background(), tc.args, &out, &stderr, "test"); got != tc.code ||
			!strings.Contains(stderr.String(), tc.text) || out.Len() != 0 {
			t.Fatalf("args=%v code=%d stdout=%s stderr=%s", tc.args, got, &out, &stderr)
		}
	}
}

func TestStorageJSONAndVersion(t *testing.T) {
	isolatedProfile(t)
	config := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(config, []byte("[monitoring]\nstorage = false\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	args := []string{"storage", "--json", "--config", config}
	if code := Run(context.Background(), args, &out, &stderr, "test"); code != 1 ||
		!json.Valid(out.Bytes()) || strings.TrimSpace(out.String()) != "[]" || !strings.Contains(stderr.String(), "disabled") {
		t.Fatalf("code=%d stdout=%s stderr=%s", code, &out, &stderr)
	}
	out.Reset()
	stderr.Reset()
	if code := Run(context.Background(), []string{"version"}, &out, &stderr, "3.2.1"); code != 0 || out.String() != "NACHT 3.2.1\n" {
		t.Fatalf("code=%d stdout=%s stderr=%s", code, &out, &stderr)
	}
}
