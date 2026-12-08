// SPDX-License-Identifier: GPL-3.0-only

package intelligence

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nacht/internal/scan"
)

func TestIntelligenceHistoryRoundTripAndEvidenceCorruption(t *testing.T) {
	state := t.TempDir()
	store := Store{State: state}
	record := scan.Record{ID: strings.Repeat("a", 32), Started: epoch, Completed: epoch.Add(time.Second), Status: "PARTIAL"}
	r, err := store.Analyze(context.Background(), record, Capture{})
	if err != nil || r.Schema != Schema || r.EvidenceDigest == "" || len(r.Results) != len(Rules()) {
		t.Fatal(r, err)
	}
	loaded, err := store.Load(record.ID, true)
	if err != nil || loaded.Evidence == nil || loaded.Evidence.Schema != EvidenceSchema ||
		loaded.Results[0].ID != r.Results[0].ID || loaded.Results[0].Version != r.Results[0].Version {
		t.Fatal(loaded, err)
	}
	if err := store.ResetBaseline(context.Background()); err != nil {
		t.Fatal(err)
	}
	dir, _ := store.directory()
	if err = os.WriteFile(filepath.Join(dir, record.ID+graphSuffix), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	loaded, err = store.Latest(true)
	if err != nil || loaded.Evidence != nil || len(loaded.Notes) == 0 || len(loaded.Results) != len(r.Results) {
		t.Fatal(loaded, err)
	}
	ids, err := store.List()
	if err != nil || len(ids) != 1 || ids[0] != record.ID {
		t.Fatal(ids, err)
	}
	for _, format := range []string{"json", "txt", "markdown", "html"} {
		path, err := store.Export(loaded, format, true)
		if err != nil {
			t.Fatal(format, err)
		}
		fi, err := os.Stat(path)
		if err != nil || fi.Size() == 0 {
			t.Fatal(format, fi, err)
		}
	}
}

func TestInterruptedAnalysisKeepsEvidenceAndSkipsLearning(t *testing.T) {
	store := Store{State: t.TempDir()}
	record := scan.Record{ID: strings.Repeat("b", 32), Started: epoch, Completed: epoch.Add(time.Second), Status: "PARTIAL", Canceled: true}
	facts := Capture{Learn: true, Regime: BaselineInput{"boot", "online", "1s"}, Metrics: []Metric{
		{Field: "baseline.cpu", Provider: "cpu", Unit: "%", Value: 30, At: epoch, Window: Window{epoch, epoch}},
	}}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r, err := store.Analyze(ctx, record, facts)
	if err != nil || !r.Canceled || r.Learning != "interrupted" || r.Coverage.Observed != 1 {
		t.Fatal(r, err)
	}
	dir, _ := store.directory()
	if _, err := os.Stat(filepath.Join(dir, "baseline.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "catalog.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
}

func TestUnknownLearningVersionIsPreserved(t *testing.T) {
	store := Store{State: t.TempDir()}
	dir, _ := store.directory()
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "baseline.json")
	raw := []byte(`{"version":123,"series":[]}`)
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	if err := store.ResetBaseline(context.Background()); err == nil {
		t.Fatal("unknown future version reset")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != string(raw) {
		t.Fatal(string(data), err)
	}
}
