// SPDX-License-Identifier: GPL-3.0-only

package scan

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"nacht/internal/evidence"
)

func sampleCheck(id string, run func(context.Context, Input) Result) Check {
	return Check{ID: id, Name: id, Description: "fixture", Category: "fixture", Cost: "low",
		Profiles: []Profile{Quick}, ReadOnly: true, Timeout: time.Second, Run: run}
}

func TestRegistrationAndScope(t *testing.T) {
	first := sampleCheck("first", func(context.Context, Input) Result { return Result{Status: Pass} })
	extra := first
	extra.ID, extra.Category, extra.Profiles = "integrity", "optional", nil
	if _, err := New("test", 4, []Check{first, first}); err == nil {
		t.Fatal("duplicate ID accepted")
	}
	e, err := New("test", 4, []Check{first, extra})
	if err != nil {
		t.Fatal(err)
	}
	scope, err := e.Scope(Request{Profile: Quick})
	if err != nil || len(scope) != 1 || scope[0].ID != "first" {
		t.Fatalf("scope=%v err=%v", scope, err)
	}
	scope, err = e.Scope(Request{Profile: Custom, Scope: []string{"fixture", "first"}, Include: []string{"integrity"}})
	if err != nil || len(scope) != 2 {
		t.Fatalf("scope=%v err=%v", scope, err)
	}
	if _, err := e.Scope(Request{Profile: Custom, Scope: []string{"missing"}}); err == nil {
		t.Fatal("unknown group accepted")
	}
}

func TestPartialDiagnosticEvidenceSurvivesAggregation(t *testing.T) {
	for _, status := range []Status{Unavailable, Warning} {
		check := sampleCheck("hardware", func(context.Context, Input) Result {
			return Result{Status: status, Missing: evidence.Partial, Intelligence: &evidence.WindowsIntelligence{
				Diagnostics: []evidence.DiagnosticDataset{{Reason: evidence.Partial, Rows: []evidence.DiagnosticRow{{Entity: "fixture"}}}},
			}}
		})
		engine, err := New("test", 1, []Check{check})
		if err != nil {
			t.Fatal(err)
		}
		r, err := engine.Run(context.Background(), Request{Profile: Quick, Input: Input{Extended: true}}, nil)
		if err != nil || r.Status != "PARTIAL" || r.Checks[0].Status != status || len(r.Extended.Windows.Diagnostics[0].Rows) != 1 {
			t.Fatalf("status %s lost partial evidence: %+v, %v", status, r, err)
		}
	}
}

func TestBoundedWorkersAndTimeout(t *testing.T) {
	var active, peak atomic.Int32
	release := make(chan struct{})
	defer close(release)
	checks := []Check{}
	for _, name := range []string{"a", "b", "c", "d", "e"} {
		c := sampleCheck(name, func(ctx context.Context, _ Input) Result {
			n := active.Add(1)
			for previous := peak.Load(); n > previous && !peak.CompareAndSwap(previous, n); previous = peak.Load() {
			}
			defer active.Add(-1)
			if name == "a" {
				<-release
				return Result{Status: Pass}
			}
			select {
			case <-ctx.Done():
				return Result{Status: Timeout}
			case <-time.After(5 * time.Millisecond):
				return Result{Status: Pass}
			}
		})
		if name == "a" {
			c.Timeout = 45 * time.Millisecond
		}
		checks = append(checks, c)
	}
	e, err := New("test", 2, checks)
	if err != nil {
		t.Fatal(err)
	}
	r, err := e.Run(context.Background(), Request{Profile: Quick}, nil)
	if err != nil || r.Status != "PARTIAL" || r.Checks[0].Status != Timeout || peak.Load() > 2 {
		t.Fatalf("record=%+v err=%v peak=%d", r, err, peak.Load())
	}
	for _, c := range r.Checks[1:] {
		if c.Status != Pass {
			t.Fatalf("%s=%s", c.CheckID, c.Status)
		}
	}
	r, err = e.Run(context.Background(), Request{Profile: Custom, Scope: []string{"a"}}, nil)
	if err != nil || r.Checks[0].Status != Unavailable {
		t.Fatalf("overlapping hung check was not prevented: %+v %v", r.Checks, err)
	}
}

func TestCancellationPreservesResultAndProgress(t *testing.T) {
	passed := sampleCheck("pass", func(context.Context, Input) Result {
		return Result{Status: Pass,
			Findings: []Finding{{ID: "one"}, {ID: "one"}}}
	})
	waiting := sampleCheck("wait", func(ctx context.Context, _ Input) Result { <-ctx.Done(); return Result{Status: Skipped} })
	e, err := New("test", 1, []Check{passed, waiting})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var events []Progress
	r, err := e.Run(ctx, Request{Profile: Quick}, func(p Progress) {
		events = append(events, p)
		if p.Completed == 1 {
			cancel()
		}
	})
	if !errors.Is(err, context.Canceled) || !r.Canceled || r.Checks[0].Status != Pass || r.Checks[1].Status != Skipped || len(r.Findings) != 1 {
		t.Fatalf("record=%+v err=%v", r, err)
	}
	if events[0].Phase != "INITIALIZING" || events[len(events)-1].Completed != 2 {
		t.Fatal(events)
	}
}
