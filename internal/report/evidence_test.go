// SPDX-License-Identifier: GPL-3.0-only

package report

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nacht/internal/evidence"
	"nacht/internal/scan"
)

func TestEvidenceStoreLegacyAndDigestMismatch(t *testing.T) {
	store := Store{State: t.TempDir(), Limit: 1}
	const id = "0123456789abcdef0123456789abcdef"
	r := scan.Record{ID: id, Version: "0.2.0", Profile: scan.Quick,
		Checks: []scan.Result{{CheckID: "test.check", Status: scan.Info}}, Findings: []scan.Finding{}}
	if _, err := store.Save(context.Background(), r); err != nil {
		t.Fatal(err)
	}
	if old, err := store.LoadEvidence(id); err != nil || old.State != "unavailable" ||
		old.Issue != evidence.SourceAbsent || old.Manifest != nil || old.Coverage != nil {
		t.Fatalf("legacy record should have unknown coverage: %+v %v", old.Snapshot, err)
	}
	s := evidence.Empty("")
	f := evidence.Field{CheckID: "test.check", ID: "check.execution", Scope: "fixture"}
	s.State, s.Manifest = "complete", &evidence.Manifest{Version: 1, Profile: "quick", Fields: []evidence.Field{f}}
	s.Observations = []evidence.Observation{{ID: "obs-1", Field: f, State: evidence.Observed}}
	s.Coverage = &evidence.Coverage{Checks: evidence.Count(s.Observations), Fields: evidence.Count(nil)}
	r.Extended = &s
	if saved, err := store.Save(context.Background(), r); err != nil || saved.Extended.State != "complete" {
		t.Fatalf("save evidence: %+v %v", saved.Extended, err)
	}
	if load, err := store.LoadEvidence(id); err != nil || load.State != "complete" {
		t.Fatalf("load evidence: %+v %v", load.Snapshot, err)
	}
	// The export entry point receives a legacy projection from history.
	legacy, err := store.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	for _, format := range []string{"html", "markdown", "txt", "json"} {
		path, err := store.Export(legacy, format)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		wantCoverage := format != "json"
		if strings.Contains(string(raw), "test.check / check.execution · observed") != wantCoverage {
			t.Fatalf("%s evidence coverage: %s", format, raw)
		}
	}
	r.Version, r.Extended = "0.2.0-replayed", nil
	raw, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(store.State, "scans", id+".json"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	if fallback, err := store.LoadEvidence(id); err != nil || fallback.State != "unavailable" ||
		fallback.Issue != evidence.Malformed || fallback.Record.Version != r.Version {
		t.Fatalf("sidecar must match exact record bytes: %+v %v", fallback, err)
	}
	r.ID = strings.Repeat("a", 32)
	if _, err := store.Save(context.Background(), r); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(store.State, "scans", id+evidenceSuffix)); !os.IsNotExist(err) {
		t.Fatalf("rotated record sidecar remains: %v", err)
	}
}

func TestSaveReportsEvidenceFailureAndKeepsLegacyRecord(t *testing.T) {
	store := Store{State: t.TempDir(), Limit: 5}
	r := fixture(strings.Repeat("c", 32), time.Now())
	r.Extended = &evidence.Snapshot{State: "complete"}
	saved, err := store.Save(context.Background(), r)
	if !errors.Is(err, evidence.Malformed) || saved.Extended.Issue != evidence.Malformed {
		t.Fatalf("invalid evidence was not reported: %v, %v", saved.Extended, err)
	}
	if _, err := store.Load(r.ID); err != nil {
		t.Fatal(err)
	}
}
