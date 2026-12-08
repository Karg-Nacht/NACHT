// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"context"
	"fmt"
	"strings"
	"time"

	"nacht/internal/core"
	"nacht/internal/telemetry"
)

type resourceState struct {
	since, last time.Time
	active      bool
}

type resourceRule struct {
	id, capability                string
	name, description, unit, next string
	threshold, recovery           float64
	lower                         bool
}

func (r resourceRule) update(s *resourceState, at time.Time, value *float64, now time.Time, duration, gap time.Duration) {
	if value == nil || at.IsZero() || now.Sub(at) > gap || at.Sub(now) > gap {
		*s = resourceState{}
		return
	}
	if !at.After(s.last) {
		return
	}
	if !s.last.IsZero() && at.Sub(s.last) > gap {
		*s = resourceState{}
	}
	s.last = at
	violates := *value >= r.threshold
	recovered := *value <= r.recovery
	if r.lower {
		violates, recovered = *value <= r.threshold, *value >= r.recovery
	}
	if recovered || (!s.active && !violates) {
		s.since, s.active = time.Time{}, false
		return
	}
	if s.since.IsZero() {
		s.since = at
	}
	if at.Sub(s.since) >= duration {
		s.active = true
	}
}

func (a *App) rules() [3]resourceRule {
	d := a.Settings.Diagnostics
	return [3]resourceRule{
		{"resource.cpu_sustained", "cpu.utilization", "Sustained CPU utilization", "CPU utilization stayed above its configured threshold", "%", "Review CPU use in Processes.", d.HighCPUPercent, d.HighCPUPercent - 5, false},
		{"resource.memory_sustained", "memory.utilization", "Sustained memory utilization", "Memory utilization stayed above its configured threshold", "%", "Review RAM use in Processes.", d.HighMemoryPercent, d.HighMemoryPercent - 5, false},
		{"resource.low_available_memory", "memory.available", "Low available memory", "Available memory stayed below its configured threshold", " MiB", "Review memory use and system pressure.", float64(d.LowAvailableMemoryMiB), float64(d.LowAvailableMemoryMiB) * 1.1, true},
	}
}

func (a *App) observeResources(s telemetry.Snapshot) {
	a.rulesMu.Lock()
	defer a.rulesMu.Unlock()
	duration := time.Duration(a.Settings.Diagnostics.SustainedSeconds) * time.Second
	gap := max(4*time.Second, 3*time.Duration(a.Settings.General.RefreshInterval)*time.Second)
	values := [3]telemetry.Number{s.CPU.Usage, s.Memory.Usage, {}}
	if s.Memory.Available.Value != nil {
		available := float64(*s.Memory.Available.Value) / (1 << 20)
		values[2] = telemetry.Reading(s.Memory.Available.CollectedAt, "memory.available", "MiB", s.Memory.Available.Source, available)
	}
	for i, rule := range a.rules() {
		val := values[i]
		if rule.threshold > 0 {
			rule.update(&a.resourceRules[i], val.CollectedAt, val.Value, s.CollectedAt, duration, gap)
		}
	}
}

func (a *App) resourceFindings() []Check {
	a.rulesMu.Lock()
	defer a.rulesMu.Unlock()
	checks := []Check{}
	for i, rule := range a.rules() {
		state := a.resourceRules[i]
		if state.active {
			checks = append(checks, Check{rule.name, Warning, rule.description,
				fmt.Sprintf("Threshold %.0f%s, lasted %s", rule.threshold, rule.unit, state.last.Sub(state.since).Round(time.Second)), rule.next})
		}
	}
	return checks
}

type Finding struct {
	RuleID               string   `json:"rule_id"`
	Category             string   `json:"category"`
	RequiredCapabilities []string `json:"required_capabilities"`
	Severity             string   `json:"severity"`
	Name                 string   `json:"name"`
	Description          string   `json:"description"`
	Evidence             string   `json:"evidence"`
	Recommendation       string   `json:"recommendation"`
}

type DetailedChecks struct {
	Checks       []Check           `json:"checks"`
	Findings     []Finding         `json:"findings"`
	Capabilities []core.Assessment `json:"capabilities"`
	Providers    []core.Health     `json:"providers"`
}

func providerChecks(providers []core.Health) []Check {
	checks := []Check{}
	for _, p := range providers {
		if p.Failures >= 3 && p.LastSuccess != nil && p.Health == core.Unavailable {
			checks = append(checks, Check{"Provider " + p.ID, Warning, "Repeated collection failures", p.LastError, "Inspect the provider and its local data source."})
		}
	}
	return checks
}

func (a *App) Details(ctx context.Context, s telemetry.Snapshot, capabilities []core.Assessment) DetailedChecks {
	providers := a.Registry().Providers()
	checks := a.Checks(ctx, s)
	findings := []Finding{}
	add := func(id, category string, required []string, c Check) {
		severity := c.Status
		if severity == Unavailable {
			severity = Info
		}
		findings = append(findings, Finding{id, category, required, severity, c.Name, c.Description, c.Evidence, c.Next})
	}
	for _, c := range checks {
		for _, rule := range a.rules() {
			if c.Name == rule.name {
				add(rule.id, "resources", []string{rule.capability}, c)
			}
		}
		switch {
		case strings.HasPrefix(c.Name, "Disk space ") && c.Status == Warning:
			add("storage.low_free_space", "storage", []string{"storage.usage"}, c)
		case strings.HasPrefix(c.Name, "Disk space ") && c.Status == Unavailable:
			add("storage.volume_unavailable", "storage", []string{"storage.usage"}, c)
		case strings.HasPrefix(c.Name, "Provider "):
			add("provider.repeated_failure", "system", []string{}, c)
		}
	}
	for _, capability := range capabilities {
		if capability.Status == core.Restricted || capability.Status == core.Stale {
			add("capability."+string(capability.Status), capability.Category, []string{capability.ID},
				Check{capability.Name, Info, capability.Description, capability.Reason, "Inspect the capability and its provider."})
		}
	}
	return DetailedChecks{Checks: checks, Findings: findings, Capabilities: capabilities, Providers: providers}
}
