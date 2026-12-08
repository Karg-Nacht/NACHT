// SPDX-License-Identifier: GPL-3.0-only

package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"nacht/internal/intelligence"
)

func TestAnalysisCLIKeepsInterruptedReport(t *testing.T) {
	isolatedProfile(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stderr := &cancelAfterCheck{cancel: cancel}
	var stdout bytes.Buffer
	code := Run(ctx, []string{"intelligence", "run", "--learn", "--duration", "3s", "--progress", "--json"}, &stdout, stderr, "test")
	var report intelligence.Report
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil || code != 130 || !report.Canceled || report.ScanID == "" || report.Learning != "interrupted" {
		t.Fatalf("exit %d, report %+v, error %v and stderr %s", code, report, err, stderr.String())
	}
	stdout.Reset()
	if code := Run(context.Background(), []string{"intelligence", "show", report.ScanID, "--json", "--details"}, &stdout, new(bytes.Buffer), "test"); code != 0 {
		t.Fatalf("interrupted report was unavailable: %d", code)
	}
}

func TestAnalysisCLIListsTypedRulesAndKeepsLegacyScanShape(t *testing.T) {
	isolatedProfile(t)
	run := func(args ...string) []byte {
		t.Helper()
		var out, diagnostics bytes.Buffer
		if code := Run(context.Background(), args, &out, &diagnostics, "test"); code != 0 {
			t.Fatalf("exit %d: %s", code, diagnostics.String())
		}
		return out.Bytes()
	}
	var rules []intelligence.Rule
	if err := json.Unmarshal(run("intelligence", "rules", "--json"), &rules); err != nil || len(rules) != 3 || intelligence.ValidateRules(rules) != nil {
		t.Fatal(rules, err)
	}
	var ids []string
	if err := json.Unmarshal(run("intelligence", "list", "--json"), &ids); err != nil || len(ids) != 0 {
		t.Fatal(ids, err)
	}
	var reset map[string]bool
	if err := json.Unmarshal(run("intelligence", "reset-baseline", "--json"), &reset); err != nil || !reset["baseline_reset"] {
		t.Fatal(reset, err)
	}
	var record map[string]json.RawMessage
	if err := json.Unmarshal(run("scan", "custom", "--checks", "system.host", "--json"), &record); err != nil || record["checks"] == nil ||
		record["schema"] != nil || record["evidence"] != nil || record["analysis"] != nil {
		t.Fatal(record, err)
	}
}
