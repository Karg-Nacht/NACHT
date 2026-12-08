// SPDX-License-Identifier: GPL-3.0-only

package intelligence

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"nacht/internal/evidence"
)

func BenchmarkHardwareBaselinePersistence(b *testing.B) {
	store := Store{State: b.TempDir()}
	now := time.Now().UTC()
	baseline := Baseline{Version: BaselineVersion, Series: make([]Series, maxSeries)}
	for i := range baseline.Series {
		series := Series{Key: fmt.Sprintf("%032x", i), Last: now, Samples: make([]Sample, maxSamples)}
		for j := range series.Samples {
			series.Samples[j] = Sample{At: now.Add(-time.Duration(maxSamples-1-j) * minInterval), Value: float64(j)}
		}
		baseline.Series[i] = series
	}
	b.ReportAllocs()
	for b.Loop() {
		err := store.update(context.Background(), func(dir string) error {
			return writeJSON(filepath.Join(dir, "baseline.json"), baseline, maxBaselineBytes)
		})
		if err != nil {
			b.Fatal(err)
		}
	}
}

func TestNVMeDuplicateDescriptorIdentityIsScoped(t *testing.T) {
	now := time.Now().UTC()
	p := projection{window: Window{now.Add(-time.Second), now}, key: make([]byte, 32)}
	ds := evidence.DiagnosticDataset{Provider: "PV17", Observed: now, Rows: []evidence.DiagnosticRow{
		{Entity: "disk-a", StorageIdentity: "duplicated", Values: map[string]string{"kind": "disk", "media_errors": "8"}},
		{Entity: "disk-b", StorageIdentity: "duplicated", Values: map[string]string{"kind": "disk", "media_errors": "12"}},
	}}
	p.hardwareMeasurements(ds, nil, nil)
	if len(p.observations) == 0 {
		t.Fatal("No scoped evidence")
	}
	for _, observation := range p.observations {
		if observation.Entity.Quality != "scoped" {
			t.Fatalf("Ambiguous descriptor admitted to exact history: %+v", observation)
		}
	}
}

func TestNVMeMediaCounterGrowthExcludesResetAndOtherDrive(t *testing.T) {
	now := time.Now().UTC()
	device := Entity{Kind: "storage-device", ID: "test-id", Quality: "exact"}
	makeSample := func(entity Entity, count string, at time.Time) Observation {
		value := Text(count)
		return Observation{Entity: entity, Provider: "PV17", Field: "hardware.storage.media_errors", Value: &value, At: at,
			Window: Window{at, at}, State: evidence.Observed, Freshness: "current"}
	}
	previous := makeSample(device, "18446744073709551616", now.Add(-time.Hour))
	graph := Graph{Window: Window{now.Add(-time.Second), now}}
	for _, tt := range []struct {
		entity Entity
		value  string
		want   int
	}{
		{device, "18446744073709551617", 1}, {device, "1", 0}, {device, "18446744073709551616", 0},
		{Entity{Kind: "storage-device", ID: "other", Quality: "exact"}, "18446744073709551617", 0},
	} {
		graph.Observations = []Observation{makeSample(tt.entity, tt.value, now)}
		if got := growingMediaErrors(graph, []Observation{previous}); len(got) != tt.want {
			t.Fatalf("Unexpected NVMe result for %q: %+v", tt.value, got)
		}
	}
}
