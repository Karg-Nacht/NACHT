// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"context"
	"testing"
	"time"

	"nacht/internal/config"
	"nacht/internal/control"
	"nacht/internal/telemetry"
)

func TestDetailedChecksReportStableRuleIdentity(t *testing.T) {
	a := &App{Settings: config.Defaults(), Control: control.Manager{Platform: mockPlatform{}}}
	at := time.Now()
	a.resourceRules[0] = resourceState{since: at.Add(-18 * time.Second), last: at, active: true}
	details := a.Details(context.Background(), telemetry.Snapshot{}, nil)
	if len(details.Findings) != 1 || details.Findings[0].RuleID != "resource.cpu_sustained" ||
		details.Findings[0].Severity != Warning || details.Findings[0].RequiredCapabilities[0] != "cpu.utilization" {
		t.Fatalf("findings=%+v", details.Findings)
	}
}

func TestResourceRuleDurationHysteresisAndGaps(t *testing.T) {
	rule := resourceRule{threshold: 90, recovery: 85}
	state := resourceState{}
	at := time.Now()
	high, between, recovered := 92.0, 87.0, 85.0
	const duration = 3 * time.Second
	const gap = 2 * time.Second
	update := func(second int, value *float64) {
		sample := at.Add(time.Duration(second) * time.Second)
		rule.update(&state, sample, value, sample, duration, gap)
	}
	update(0, &high)
	update(1, &high)
	update(1, &high)
	if state.active {
		t.Fatal("transient or repeated sample activated the rule")
	}
	update(2, &high)
	update(3, &high)
	if !state.active {
		t.Fatal("sustained load did not activate")
	}
	update(4, &between)
	if !state.active {
		t.Fatal("hysteresis released above the recovery threshold")
	}
	update(5, &recovered)
	if state.active {
		t.Fatal("recovery threshold did not release")
	}
	update(6, &high)
	update(9, &high)
	if state.active {
		t.Fatal("samples across a stale gap were treated as continuous")
	}
	update(10, nil)
	if !state.last.IsZero() {
		t.Fatal("missing data was treated as a sample")
	}
	rule.update(&state, at.Add(time.Hour), &high, at, duration, gap)
	update(11, &high)
	if !state.last.Equal(at.Add(11*time.Second)) || state.active {
		t.Fatal("a future timestamp blocked subsequent valid samples")
	}
}
