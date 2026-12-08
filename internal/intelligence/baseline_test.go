// SPDX-License-Identifier: GPL-3.0-only

package intelligence

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func baselineWindow(b *Baseline, at time.Time, value float64, context BaselineInput) BaselineStatus {
	window := Window{at, at}
	o := fixture("baseline.cpu", "cpu", host, Number(value))
	o.At, o.Collected, o.Window = at, at, window
	status, _ := b.assess(NewGraph("scan", window, []Observation{o}, nil), context, nil)
	return status[0]
}

func TestBaselineWarmupSpikeAndPoisoning(t *testing.T) {
	b := Baseline{}
	regime := BaselineInput{"boot-a", "online", "60s"}
	at := epoch
	next := func(value float64) BaselineStatus {
		at = at.Add(time.Minute)
		return baselineWindow(&b, at, value, regime)
	}
	for _, value := range []float64{25, 24, 23, 26, 27, 24, 25, 26} {
		if state := next(value); state.State != "insufficient_history" {
			t.Fatal(state)
		}
	}
	if st := next(85); st.State != "elevated" {
		t.Fatal(st)
	}
	for _, value := range []float64{25, 26, 24, 28, 21, 27} {
		if st := next(value); st.State != "normal" {
			t.Fatal(st)
		}
	}
	n := len(b.Series[0].Samples)
	learnedTrend := b.Series[0].EWMA
	for i := 0; i < 20; i++ {
		st := next(95)
		if i >= 2 && st.State != "sustained_deviation" {
			t.Fatal(st)
		}
	}
	if len(b.Series[0].Samples) != n || b.Series[0].EWMA != learnedTrend {
		t.Fatal("outliers contaminated training")
	}
	at = at.Add(3 * time.Hour)
	if st := next(95); st.State != "elevated" {
		t.Fatal(st)
	}
	if st := baselineWindow(&b, at, 95, regime); st.State != "insufficient_history" {
		t.Fatal(st)
	}
	regime.Power = "offline"
	if st := next(35); st.Samples != 1 || st.State != "insufficient_history" {
		t.Fatal(st)
	}
	regime.Boot = ""
	if st := next(35); st.State != "incompatible_regime" {
		t.Fatal(st)
	}
}

func TestWave041BaselineRejectsOverlapsAndConflicts(t *testing.T) {
	b := Baseline{}
	regime := BaselineInput{"boot-a", "online", "60s"}
	baselineWindow(&b, epoch, 25, regime)
	at := epoch.Add(time.Minute)
	window := Window{epoch.Add(-time.Second), at}
	o := fixture("baseline.cpu", "cpu", host, Number(25))
	o.At, o.Collected, o.Window = at, at, window
	states, _ := b.assess(NewGraph("scan", window, []Observation{o}, nil), regime, nil)
	if len(states) != 1 || states[0].Samples != 1 || len(b.Series[0].Samples) != 1 {
		t.Fatalf("overlapping window trained the baseline: %+v", states)
	}
	window.Start = epoch.Add(time.Second)
	o.Window = window
	conflict := o
	conflict.Provider = "other"
	value := Number(90)
	conflict.Value = &value
	g := NewGraph("scan", window, []Observation{o, conflict}, nil)
	states, _ = b.assess(g, regime, Conflicts(g))
	if len(states) == 0 || states[0].State != "conflicting_evidence" || len(b.Series) != 1 || len(b.Series[0].Samples) != 1 {
		t.Fatalf("conflicting windows trained the baseline: %+v", states)
	}
}

func TestBaselineDriftRetentionAndCorruption(t *testing.T) {
	b := Baseline{}
	regime := BaselineInput{"boot", "online", "60s"}
	at := epoch
	drift := false
	for i := 0; i < 200; i++ {
		at = at.Add(time.Minute)
		st := baselineWindow(&b, at, 20+float64(i)/22, regime)
		drift = drift || st.State == "baseline_drift"
	}
	if !drift || len(b.Series[0].Samples) != maxSamples || b.Series[0].Anchor <= 25 {
		t.Fatal(drift, b.Series[0])
	}
	at = at.Add(8 * 24 * time.Hour)
	if st := baselineWindow(&b, at, 35, regime); st.Samples != 1 {
		t.Fatal(st)
	}

	state := t.TempDir()
	store := Store{State: state}
	dir, _ := store.directory()
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "baseline.json")
	if err := os.WriteFile(path, []byte("{broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, corrupt, err := readBaseline(dir); !corrupt || err != nil {
		t.Fatal(corrupt, err)
	}
	legacy := filepath.Join(state, "unrelated-report.json")
	if err := os.WriteFile(legacy, []byte("existing"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := store.ResetBaseline(context.Background()); err != nil {
		t.Fatal(err)
	}
	if recovered, corrupt, err := readBaseline(dir); corrupt || err != nil || len(recovered.Series) != 0 {
		t.Fatal(recovered, corrupt, err)
	}
	if data, err := os.ReadFile(legacy); err != nil || string(data) != "existing" {
		t.Fatal(err, string(data))
	}
}
