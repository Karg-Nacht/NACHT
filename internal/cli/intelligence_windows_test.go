// SPDX-License-Identifier: GPL-3.0-only

package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"nacht/internal/scan"
)

func TestScanProfilePlanAndLocalReports(t *testing.T) {
	isolatedProfile(t)
	run := func(args ...string) (int, []byte, string) {
		t.Helper()
		var out, diagnostics bytes.Buffer
		code := Run(context.Background(), args, &out, &diagnostics, "test")
		return code, out.Bytes(), diagnostics.String()
	}
	for _, profile := range scan.Profiles() {
		args := []string{"scan", string(profile), "--plan", "--json"}
		if profile == scan.Custom {
			args = append(args, "--checks", "storage")
		}
		code, raw, errText := run(args...)
		var scope []scan.Check
		if code != 0 || json.Unmarshal(raw, &scope) != nil || len(scope) == 0 {
			t.Fatalf("%s: code=%d scope=%q stderr=%q", profile, code, raw, errText)
		}
	}
	code, raw, diagnostics := run("scan", "custom", "--checks", "system.host", "--json", "--progress")
	var r scan.Record
	if code != 0 || json.Unmarshal(raw, &r) != nil || len(r.Checks) != 1 || r.Checks[0].CheckID != "system.host" ||
		!strings.Contains(diagnostics, "CHECK_COMPLETED") {
		t.Fatalf("%d %s %s", code, raw, diagnostics)
	}
	code, show, diagnostics := run("reports", "show", r.ID, "--json")
	if code != 0 || !json.Valid(show) {
		t.Fatalf("%d %q %q", code, show, diagnostics)
	}
	for _, format := range []string{"html", "json", "markdown", "txt"} {
		code, raw, diagnostics := run("reports", "export", r.ID, "--format", format, "--json")
		var data map[string]string
		if code != 0 || json.Unmarshal(raw, &data) != nil {
			t.Fatalf("%s %d %q %q", format, code, raw, diagnostics)
		}
		if info, err := os.Stat(data["report_path"]); err != nil || info.Size() == 0 {
			t.Fatalf("%s %v", format, err)
		}
	}
	code, raw, diagnostics = run("reports", "compare", r.ID, r.ID, "--json")
	if code != 0 || !json.Valid(raw) {
		t.Fatalf("%d %q %q", code, raw, diagnostics)
	}
}

type cancelAfterCheck struct {
	bytes.Buffer
	cancel context.CancelFunc
}

func (w *cancelAfterCheck) Write(p []byte) (int, error) {
	if bytes.Contains(p, []byte("CHECK_COMPLETED")) {
		w.cancel()
	}
	return w.Buffer.Write(p)
}

func TestInterruptedScanKeepsCompletedChecks(t *testing.T) {
	isolatedProfile(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stderr := &cancelAfterCheck{cancel: cancel}
	var stdout bytes.Buffer
	code := Run(ctx, []string{"scan", "custom", "--checks", "system.host", "--json", "--progress"}, &stdout, stderr, "test")
	var r scan.Record
	if code != 130 || json.Unmarshal(stdout.Bytes(), &r) != nil || !r.Canceled || r.Status != "PARTIAL" ||
		len(r.Checks) != 1 || r.Checks[0].Status != scan.Info {
		t.Fatalf("code=%d record=%+v stderr=%s", code, r, stderr.String())
	}
	stdout.Reset()
	if got := Run(context.Background(), []string{"reports", "show", r.ID, "--json"}, &stdout, new(bytes.Buffer), "test"); got != 0 || !json.Valid(stdout.Bytes()) {
		t.Fatalf("partial scan missing from local history: %d %q", got, stdout.String())
	}
}
