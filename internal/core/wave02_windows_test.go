// SPDX-License-Identifier: GPL-3.0-only

package core

import (
	"context"
	"errors"
	"testing"
	"time"

	"nacht/internal/evidence"
)

func TestRegistryRetainsScopedObservationAtCutoff(t *testing.T) {
	r := New("windows", nil, true, nil)
	const id = "test-events"
	if err := r.RegisterCapability(Capability{ID: id, Name: "fixture events", Platforms: []string{"windows"}}); err != nil {
		t.Fatal(err)
	}
	published, release, exited := make(chan struct{}), make(chan struct{}), make(chan struct{})
	if err := r.Register(Provider{Metadata: Metadata{ID: id, Name: "fixture events", Platforms: []string{"windows"},
		Capabilities: []string{id}, Timeout: 2 * time.Second, Interval: 3 * time.Second},
		Collect: func(ctx context.Context) (Observation, error) {
			defer close(exited)
			PublishObservation(ctx, Observation{Data: "immutable fixture event",
				Samples: []Sample{{Capability: id, Status: Partial, Value: 1}}})
			close(published)
			<-release
			return Observation{}, ctx.Err()
		}}); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	start := time.Now()
	pollDone := make(chan struct{})
	go func() {
		defer close(pollDone)
		r.Poll(ctx, []string{id}, false, true, true)
	}()
	<-published
	defer func() { close(release); <-exited }()
	if v, err := r.DataSince(id, start); v != "immutable fixture event" || !errors.Is(err, evidence.Partial) {
		t.Fatalf("active attempt lost partial evidence: %v, %v", v, err)
	}
	if v, err := r.DataSince(id, start.Add(3*time.Second)); v != nil || !errors.Is(err, evidence.Stale) {
		t.Fatalf("old attempt crossed observation epochs: %v, %v", v, err)
	}
	cancel()
	<-pollDone
	if v, _ := r.DataSince(id, start); v != "immutable fixture event" {
		t.Fatalf("cancellation lost the checkpoint: %v", v)
	}
}

func TestScopedRegistryPreferences(t *testing.T) {
	r := New("windows", map[string]string{"network.test_scope": "preferred"}, false, nil)
	if r.AllowsProvider("network.test_scope", "other") || !r.AllowsProvider("network.test_scope", "preferred") ||
		!r.AllowsProvider("process.test_scope", "default") {
		t.Fatal("scoped provider policy differs from capability arbitration")
	}
	r = New("windows", map[string]string{"network.test_scope": "preferred"}, true, nil)
	if !r.AllowsProvider("network.test_scope", "other") {
		t.Fatal("fallback policy rejected the compatible source")
	}
}
