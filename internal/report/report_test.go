// SPDX-License-Identifier: GPL-3.0-only

package report

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nacht/internal/scan"
)

func fixture(id string, at time.Time) scan.Record {
	f := scan.Finding{ID: strings.Repeat("a", 20), Fingerprint: "stable", Severity: "medium", Confidence: "high",
		Entity: `C:\Users\Private\app.exe`, Title: "<script>alert(1)</script>",
		Evidence: []scan.Evidence{{Source: "test", Value: "password: private"}}, FirstSeen: at, LastSeen: at}
	return scan.Record{ID: id, Profile: scan.Security, Started: at, Completed: at, Status: "COMPLETED", Findings: []scan.Finding{f},
		Checks: []scan.Result{{CheckID: "test", Status: scan.Info, FindingIDs: []string{f.ID}, Data: map[string]any{
			"counter": uint64(9007199254740997), "arguments": "--secret something", "owner": "OtherUser",
			"file": `C:\Users\Private\app.exe`}, Evidence: []scan.Evidence{{Source: "test", Value: "sensitive sentinel", Sensitive: true}}}}}
}

func TestReportRedactionAndEscaping(t *testing.T) {
	record := fixture(strings.Repeat("a", 32), time.Now())
	record.Checks[0].Summary = "Authorization: Bearer synthetic-header-value\nProxy-Authorization: Basic synthetic-basic-value"
	r, err := Clean(record, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, format := range []string{"json", "html", "markdown", "txt"} {
		var b bytes.Buffer
		if err := Render(&b, r, format); err != nil {
			t.Fatal(err)
		}
		out := b.String()
		if !strings.Contains(out, "9007199254740997") {
			t.Fatalf("%s lost exact counter", format)
		}
		for _, raw := range []string{"OtherUser", "Private", "something", "sensitive sentinel", "synthetic-header-value", "synthetic-basic-value", "<script>"} {
			if strings.Contains(out, raw) && (raw != "<script>" || format != "txt") {
				t.Fatalf("%s leaked %q", format, raw)
			}
		}
	}
}

func TestHistoryRotationComparisonAndReview(t *testing.T) {
	ctx := context.Background()
	store := Store{State: t.TempDir(), Limit: 2}
	start := time.Unix(100, 0).UTC()
	a := fixture(strings.Repeat("a", 32), start)
	a, err := store.Save(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	path, err := store.Export(a, "html")
	if err != nil {
		t.Fatal(err)
	}
	b := fixture(strings.Repeat("b", 32), start.Add(time.Minute))
	b.Findings[0].Severity = "high"
	b, err = store.Save(ctx, b)
	if err != nil || b.Findings[0].FirstSeen != start || b.Findings[0].Lifecycle != "updated" {
		t.Fatalf("%+v %v", b, err)
	}
	if cmp := Compare(a, b); len(cmp.Findings) != 1 || cmp.Findings[0].Lifecycle != "updated" {
		t.Fatal(cmp)
	}
	if err := store.Review(ctx, b.Findings[0].ID); err != nil {
		t.Fatal(err)
	}
	if stamp, err := store.Reviewed(b.Findings[0].ID); err != nil || stamp.IsZero() {
		t.Fatal(stamp, err)
	}
	c := fixture(strings.Repeat("c", 32), start.Add(2*time.Minute))
	c.Findings = nil
	c.Checks[0].FindingIDs = nil
	if cmp := Compare(b, c); cmp.Findings[0].Lifecycle != "no longer observed" {
		t.Fatal(cmp)
	}
	c.Checks[0].Status = scan.Unavailable
	if cmp := Compare(b, c); cmp.Findings[0].Lifecycle != "coverage unavailable" {
		t.Fatal(cmp)
	}
	if _, err := store.Save(ctx, c); err != nil {
		t.Fatal(err)
	}
	if rows, err := store.List(); err != nil || len(rows) != 2 {
		t.Fatalf("%+v %v", rows, err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Load(filepath.Join("..", "reviewed")); err == nil {
		t.Fatal("invalid ID accepted")
	}
}

func TestHistorySummaryKeepsUntrustedFieldsInTheirCells(t *testing.T) {
	record := fixture(strings.Repeat("a", 32), time.Now())
	record.Version = "archived\x1b[2J"
	record.Checks[0].Summary = "observed\nPASS\tfake row"
	var b bytes.Buffer
	if err := Print(&b, record, false); err != nil {
		t.Fatal(err)
	}
	if strings.ContainsRune(b.String(), '\x1b') || strings.Contains(b.String(), "\nPASS") {
		t.Fatal("terminal controls or extra rows survived rendering")
	}
}
