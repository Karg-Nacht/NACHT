// SPDX-License-Identifier: GPL-3.0-only

package core

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func registerTestCapability(t *testing.T, r *Registry, id string) {
	t.Helper()
	if err := r.RegisterCapability(Capability{ID: id, Name: id, Platforms: []string{"test"}}); err != nil {
		t.Fatal(err)
	}
}

func testProvider(id string, priority int, caps []string, fn func(context.Context) (Observation, error)) Provider {
	return Provider{Metadata: Metadata{ID: id, Name: id, Platforms: []string{"test"}, Priority: priority, Capabilities: caps,
		Timeout: time.Second, Interval: time.Minute}, Collect: fn}
}

func addTestProvider(t *testing.T, r *Registry, p Provider) {
	t.Helper()
	if err := r.Register(p); err != nil {
		t.Fatal(err)
	}
}

func assessTest(t *testing.T, r *Registry, id string) Assessment {
	t.Helper()
	for _, a := range r.Capabilities() {
		if a.ID == id {
			return a
		}
	}
	t.Fatalf("capability %s is missing", id)
	return Assessment{}
}

func TestRegistryArbitratesPerCapabilityAndRecovers(t *testing.T) {
	r := New("test", map[string]string{"gpu.temperature": "primary"}, true, nil)
	registerTestCapability(t, r, "gpu.temperature")
	registerTestCapability(t, r, "gpu.utilization")
	var up bool
	addTestProvider(t, r, testProvider("primary", 10, []string{"gpu.temperature", "gpu.utilization"}, func(context.Context) (Observation, error) {
		temp := Sample{Capability: "gpu.temperature", Status: Unavailable, Reason: "sensor disconnected"}
		if up {
			temp.Status, temp.Value = Available, 35.0
		}
		return Observation{Samples: []Sample{temp, {Capability: "gpu.utilization", Status: Available, Value: 0.0}}}, nil
	}))
	addTestProvider(t, r, testProvider("backup", 50, []string{"gpu.temperature"}, func(context.Context) (Observation, error) {
		return Observation{Samples: []Sample{{Capability: "gpu.temperature", Status: Available, Value: 41.0}}}, nil
	}))
	if err := r.ValidatePreference("gpu.utilization", "backup"); err == nil {
		t.Fatal("unrelated provider accepted")
	}
	if err := r.ValidatePreference("gpu.temperature", "primary"); err != nil {
		t.Fatal(err)
	}
	ids := []string{"primary", "backup"}
	r.Poll(context.Background(), ids, true, false, true)
	temperature := assessTest(t, r, "gpu.temperature")
	usage := assessTest(t, r, "gpu.utilization")
	if temperature.Selected != "backup" || temperature.Preferred != "primary" || !strings.Contains(temperature.Reason, "sensor disconnected") ||
		usage.Selected != "primary" || usage.Samples[0].Value != 0.0 {
		t.Fatalf("temperature=%+v usage=%+v", temperature, usage)
	}
	up = true
	r.Poll(context.Background(), ids, true, true, true)
	recovered := assessTest(t, r, "gpu.temperature")
	if recovered.Selected != "primary" || recovered.Samples[0].Provider != "primary" || recovered.Samples[0].Value != 35.0 {
		t.Fatalf("temperature=%+v", recovered)
	}
}

func TestRegistryMissingUnsupportedAndNoFallback(t *testing.T) {
	r := New("test", map[string]string{"temperature": "other"}, false, nil)
	registerTestCapability(t, r, "temperature")
	unavailable := testProvider("other", 10, []string{"temperature"}, func(context.Context) (Observation, error) {
		t.Error("incompatible provider collected metrics")
		return Observation{}, nil
	})
	unavailable.Platforms = []string{"other-os"}
	addTestProvider(t, r, unavailable)
	if err := r.Register(unavailable); err == nil {
		t.Fatal("duplicate provider accepted")
	}
	if err := r.RegisterCapability(Capability{ID: "temperature", Name: "duplicate", Platforms: []string{"test"}}); err == nil {
		t.Fatal("duplicate capability accepted")
	}
	if err := r.ValidatePreference("temperature", "other"); err == nil {
		t.Fatal("incompatible preference accepted")
	}
	addTestProvider(t, r, testProvider("available", 100, []string{"temperature"}, func(context.Context) (Observation, error) {
		return Observation{Samples: []Sample{{Capability: "temperature", Status: Available, Value: 35.0}}}, nil
	}))
	r.Poll(context.Background(), []string{"other", "available"}, true, false, true)
	value := assessTest(t, r, "temperature")
	body, err := json.Marshal(value)
	if err != nil || value.Status != Unavailable || value.Selected != "" || !strings.Contains(string(body), "\"value\":null") {
		t.Fatalf("assessment=%s err=%v", body, err)
	}
}

func TestRegistryTimeoutDoesNotDuplicateOrBlockUnrelatedProviders(t *testing.T) {
	r := New("test", nil, true, nil)
	registerTestCapability(t, r, "slow")
	registerTestCapability(t, r, "fast")
	release := make(chan struct{})
	defer close(release)
	var calls atomic.Int32
	slow := testProvider("slow", 100, []string{"slow"}, func(context.Context) (Observation, error) {
		calls.Add(1)
		<-release
		return Observation{}, nil
	})
	slow.Timeout = 30 * time.Millisecond
	addTestProvider(t, r, slow)
	addTestProvider(t, r, testProvider("fast", 100, []string{"fast"}, func(context.Context) (Observation, error) {
		return Observation{Samples: []Sample{{Capability: "fast", Status: Available, Value: 2}}}, nil
	}))
	r.Poll(context.Background(), []string{"slow", "fast"}, true, false, true)
	if fast := assessTest(t, r, "fast"); fast.Status != Available {
		t.Fatalf("fast=%+v", fast)
	}
	for i := 0; i < 4; i++ {
		r.Poll(context.Background(), []string{"slow"}, true, true, true)
	}
	_, err := r.Data("slow")
	if !errors.Is(err, context.DeadlineExceeded) || calls.Load() != 1 {
		t.Fatalf("slow calls=%d err=%v", calls.Load(), err)
	}
	health := r.Providers()[1]
	if health.ID != "slow" || health.Timeouts != 1 || health.Failures != 1 || health.RetryAt == nil {
		t.Fatalf("health=%+v", health)
	}
}

func TestRegistryBackoffCancellationAndStaleData(t *testing.T) {
	r := New("test", nil, true, nil)
	registerTestCapability(t, r, "metric")
	var calls int
	p := testProvider("provider", 100, []string{"metric"}, func(ctx context.Context) (Observation, error) {
		calls++
		if calls == 1 {
			return Observation{}, errors.New("source offline")
		}
		return Observation{Samples: []Sample{{Capability: "metric", Status: Available, Value: 0}}}, ctx.Err()
	})
	p.Interval = time.Second
	addTestProvider(t, r, p)
	ids := []string{"provider"}
	r.Poll(context.Background(), ids, true, false, true)
	r.Poll(context.Background(), ids, true, false, true)
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	r.Poll(canceled, ids, true, true, true)
	if calls != 1 {
		t.Fatalf("backoff or cancellation ignored, calls=%d", calls)
	}
	r.Poll(context.Background(), ids, true, true, true)
	if recovered := assessTest(t, r, "metric"); recovered.Status != Available {
		t.Fatalf("recovered=%+v", recovered)
	}
	r.mu.Lock()
	r.providers["provider"].updated = time.Now().Add(-time.Hour)
	r.mu.Unlock()
	stale := assessTest(t, r, "metric")
	if stale.Status != Stale || stale.Samples[0].Value != nil {
		t.Fatalf("stale=%+v", stale)
	}
	if data, err := r.Data("provider"); data != nil || err == nil {
		t.Fatalf("stale data=%+v, err=%v", data, err)
	}
}
