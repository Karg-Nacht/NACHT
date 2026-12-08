// SPDX-License-Identifier: GPL-3.0-only

package core

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"nacht/internal/evidence"
)

func windowsFixtureProvider(t *testing.T, r *Registry, id string, collect func(context.Context) (Observation, error)) {
	t.Helper()
	if err := r.RegisterCapability(Capability{ID: id, Name: id, Platforms: []string{"windows"}}); err != nil {
		t.Fatal(err)
	}
	p := testProvider(id, 100, []string{id}, collect)
	p.Platforms, p.Timeout = []string{"windows"}, 3*time.Second
	addTestProvider(t, r, p)
}

func awaitCondition(t *testing.T, predicate func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !predicate() {
		if time.Now().After(deadline) {
			t.Fatal("collector did not reach expected state")
		}
		runtime.Gosched()
	}
}

func TestWindowsRegistryCancellationKeepsLiveSubscriber(t *testing.T) {
	r := New("windows", nil, true, nil)
	entered, release := make(chan struct{}), make(chan struct{})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	windowsFixtureProvider(t, r, "shared", func(work context.Context) (Observation, error) {
		close(entered)
		select {
		case <-release:
			return Observation{Samples: []Sample{{Capability: "shared", Status: Available, Value: 0}}}, nil
		case <-work.Done():
			return Observation{}, work.Err()
		}
	})
	first, second := make(chan struct{}), make(chan struct{})
	go func() { r.Poll(ctx, []string{"shared"}, false, false, true); close(first) }()
	<-entered
	go func() { r.Poll(context.Background(), []string{"shared"}, false, false, true); close(second) }()
	awaitCondition(t, func() bool {
		r.mu.Lock()
		defer r.mu.Unlock()
		return r.providers["shared"].waiters == 2
	})
	cancel()
	<-first
	close(release)
	<-second
	if got := assessTest(t, r, "shared"); got.Status != Available || got.Samples[0].Value != 0 {
		t.Fatalf("shared observation lost: %+v", got)
	}
}

func TestWindowsRegistryStormAdmissionAndDrain(t *testing.T) {
	r := New("windows", nil, true, nil)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	before := runtime.NumGoroutine()
	var started atomic.Int32
	release := make(chan struct{})
	defer func() {
		if release != nil {
			close(release)
		}
	}()
	gate := release
	ids := make([]string, 32)
	for i := range ids {
		ids[i] = fmt.Sprintf("fixture-%02d", i)
		windowsFixtureProvider(t, r, ids[i], func(context.Context) (Observation, error) {
			started.Add(1)
			<-gate
			return Observation{}, nil
		})
	}
	r.Poll(ctx, ids, false, false, false)
	awaitCondition(t, func() bool { return started.Load() == 16 })
	if got := len(r.admission); got != 24 {
		t.Fatalf("active + queued attempts = %d, want 24", got)
	}
	if _, err := r.Data(ids[31]); !errors.Is(err, evidence.Budget) {
		t.Fatalf("queue overflow got %v", err)
	}
	cancel()
	awaitCondition(t, func() bool { return len(r.admission) == 16 })
	for range 200 {
		r.Poll(context.Background(), ids[:24], false, false, false)
	}
	if started.Load() != 16 || len(r.workers) != 16 {
		t.Fatalf("blocked calls replaced: starts %d, slots %d", started.Load(), len(r.workers))
	}
	if workers := runtime.NumGoroutine() - before; workers > 40 {
		t.Fatalf("storm left %d extra goroutines with only 16 active attempts", workers)
	}
	close(release)
	release = nil
	awaitCondition(t, func() bool { return len(r.admission) == 0 })
	if len(r.workers) != 0 {
		t.Fatal("worker tokens left after drain")
	}
}

func TestWindowsNativeQuarantineIsolationAndRecovery(t *testing.T) {
	r := New("windows", nil, true, nil)
	entered, release := make(chan struct{}), make(chan struct{})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	finished := make(chan error, 1)
	go func() {
		_, err := RunNative(ctx, r, NativeWMI, time.Second, func(context.Context) (int, error) {
			close(entered)
			<-release
			return 5, nil
		})
		finished <- err
	}()
	<-entered
	if _, err := RunNative(ctx, r, NativeWMI, time.Nanosecond, func(context.Context) (int, error) {
		t.Error("queued call entered the occupied WMI lane")
		return 0, nil
	}); !errors.Is(err, evidence.Budget) {
		t.Fatalf("queue cutoff: %v", err)
	}
	cancel()
	if err := <-finished; !errors.Is(err, context.Canceled) {
		t.Fatalf("caller cutoff: %v", err)
	}
	work := func(context.Context) (int, error) { return 7, nil }
	for range 200 {
		if _, err := RunNative(context.Background(), r, NativeWMI, time.Second, work); !errors.Is(err, evidence.Timeout) {
			t.Fatalf("quarantined family: %v", err)
		}
	}
	if n := len(r.workers); n != 1 {
		t.Fatalf("blocked call used %d workers", n)
	}
	if value, err := RunNative(context.Background(), r, NativeAutomation, time.Second, work); err != nil || value != 7 {
		t.Fatalf("unrelated family: %d %v", value, err)
	}
	close(release)
	awaitCondition(t, func() bool { return len(r.workers) == 0 })
	if value, err := RunNative(context.Background(), r, NativeWMI, time.Second, work); err != nil || value != 7 {
		t.Fatalf("recovered family: %d %v", value, err)
	}
}

func TestWindowsRegistryTimeoutBurstKeepsUnrelatedProvider(t *testing.T) {
	r := New("windows", nil, true, nil)
	release := make(chan struct{})
	defer close(release)
	ids := []string{"slow-a", "slow-b", "slow-c"}
	var calls atomic.Int32
	for _, id := range ids {
		windowsFixtureProvider(t, r, id, func(context.Context) (Observation, error) {
			calls.Add(1)
			<-release
			return Observation{}, nil
		})
		r.providers[id].provider.Timeout = 100 * time.Millisecond
	}
	windowsFixtureProvider(t, r, "quick", func(context.Context) (Observation, error) {
		return Observation{Samples: []Sample{{Capability: "quick", Value: 7, Status: Available}}}, nil
	})
	r.Poll(context.Background(), append(ids, "quick"), false, false, true)
	for _, id := range ids {
		if _, err := r.Data(id); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("in-flight %s did not time out: %v", id, err)
		}
	}
	for range 200 {
		r.Poll(context.Background(), ids, false, true, true)
	}
	if calls.Load() != 3 || len(r.workers) != 3 || assessTest(t, r, "quick").Status != Available {
		t.Fatal("timeout burst replaced blocked calls or discarded the quick provider")
	}
}

func TestWindowsRegistryFailureCooldownAndForcedRecovery(t *testing.T) {
	r := New("windows", nil, true, nil)
	var calls atomic.Int32
	windowsFixtureProvider(t, r, "fixture", func(context.Context) (Observation, error) {
		if calls.Add(1) <= 2 {
			return Observation{}, evidence.Transient
		}
		return Observation{Samples: []Sample{{Capability: "fixture", Status: Available, Value: 1}}}, nil
	})
	for range 10 {
		r.Poll(context.Background(), []string{"fixture"}, false, true, true)
	}
	if n := calls.Load(); n != 2 {
		t.Fatalf("forced retries bypassed cooldown: %d", n)
	}
	r.mu.Lock()
	r.providers["fixture"].next = time.Time{}
	r.mu.Unlock()
	r.Poll(context.Background(), []string{"fixture"}, false, false, true)
	if got := assessTest(t, r, "fixture"); got.Status != Available {
		t.Fatalf("provider did not recover: %+v", got)
	}
}
