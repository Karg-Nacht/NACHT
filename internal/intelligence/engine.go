// SPDX-License-Identifier: GPL-3.0-only

package intelligence

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"nacht/internal/evidence"
	"nacht/internal/scan"
)

// Metric is a measurement emitted by a collector that already owns sampling
// and permission checks. Its field and unit describe an unchanged source metric.
type Metric struct {
	Field, Provider, Unit string
	Scope                 string
	Process               *evidence.ProcessIdentity
	Value                 float64
	At                    time.Time
	Window                Window
	Reason                evidence.Reason
}

type Capture struct {
	Metrics         []Metric
	Regime          BaselineInput
	Learn           bool
	BootStartedNear time.Time
	Packages        map[PackageFile]PackageMatch
	PackageIssue    evidence.Reason
	PackageTime     time.Duration
	storageHistory  []Observation
}

type Coverage struct {
	Observed int                     `json:"observed"`
	Missing  int                     `json:"missing"`
	Stale    int                     `json:"stale"`
	Denied   int                     `json:"denied"`
	Omitted  int                     `json:"omitted"`
	Reasons  map[evidence.Reason]int `json:"missing_by_reason"`
}

type Metrics struct {
	TotalMicros      int64 `json:"analysis_microseconds"`
	EvidenceMicros   int64 `json:"evidence_microseconds"`
	HashMicros       int64 `json:"summed_hash_microseconds"`
	BaselineMicros   int64 `json:"baseline_microseconds"`
	ReputationMicros int64 `json:"reputation_microseconds"`
	PackageMicros    int64 `json:"package_microseconds"`
	RootMicros       int64 `json:"root_cause_microseconds"`
	RuleMicros       int64 `json:"rule_microseconds"`
	Nodes            int   `json:"nodes"`
	Edges            int   `json:"edges"`
	Observations     int   `json:"observations"`
	BaselineSamples  int   `json:"baseline_samples"`
}

type Report struct {
	Schema         string           `json:"schema"`
	ScanID         string           `json:"scan_id"`
	Window         Window           `json:"collection_window"`
	ScanStatus     string           `json:"scan_status"`
	Canceled       bool             `json:"canceled"`
	Health         string           `json:"system_health"`
	Coverage       Coverage         `json:"coverage"`
	Baselines      []BaselineStatus `json:"baselines"`
	Reputation     []Reputation     `json:"software_reputation"`
	Results        []Result         `json:"results"`
	Conflicts      []Conflict       `json:"conflicts"`
	Metrics        Metrics          `json:"metrics"`
	Notes          []string         `json:"notes,omitempty"`
	Learning       string           `json:"learning"`
	Evidence       *Graph           `json:"evidence,omitempty"`
	EvidenceDigest string           `json:"evidence_sha256,omitempty"`
}

func analyze(ctx context.Context, record scan.Record, capture Capture, key []byte, baseline *Baseline, catalog *Catalog) Report {
	start := time.Now()
	var files []fileInput
	g := normalize(record, key, capture.Regime.Boot, func(p *projection) {
		p.bootStartedNear = capture.BootStartedNear
		for _, m := range capture.Metrics[:min(len(capture.Metrics), 512)] {
			entity := host
			if m.Field == "baseline.handles" && m.Process != nil {
				entity = processEntity(m.Process)
			}
			value := Number(m.Value)
			scope := capture.Regime.Regime
			if m.Scope != "" {
				scope = m.Scope
			}
			o := Observation{Entity: entity, Field: m.Field, Provider: m.Provider, Scope: scope, Provenance: "performance.observe",
				At: m.At, Collected: m.At, Window: m.Window, Value: &value, Unit: m.Unit}
			if m.Reason.Valid() {
				o.State, o.Reason = evidence.Missing, m.Reason
			}
			p.add(o)
		}
		files = p.files(record, capture.Packages, capture.PackageIssue)
	})
	r := Report{Schema: Schema, ScanID: record.ID, Window: g.Window, ScanStatus: record.Status,
		Canceled: record.Canceled || ctx.Err() != nil, Evidence: &g, Conflicts: Conflicts(g), Results: []Result{},
		Coverage: Coverage{Omitted: g.Omitted, Reasons: map[evidence.Reason]int{}},
		Metrics:  Metrics{Nodes: len(g.Nodes), Edges: len(g.Edges), Observations: len(g.Observations)}}
	r.Metrics.EvidenceMicros = time.Since(start).Microseconds()
	r.Metrics.PackageMicros = capture.PackageTime.Microseconds()
	for _, o := range g.Observations {
		switch {
		case usable(o):
			r.Coverage.Observed++
		case o.State == evidence.Outdated:
			r.Coverage.Stale++
		case o.Reason == evidence.Restricted:
			r.Coverage.Denied++
		default:
			r.Coverage.Missing++
		}
		if o.Reason.Valid() {
			r.Coverage.Reasons[o.Reason]++
		}
	}
	for _, input := range files {
		r.Metrics.HashMicros += input.hashTime.Microseconds()
	}
	learn := capture.Learn && !r.Canceled
	r.Learning = "analysis_only"
	if learn {
		r.Learning = "eligible"
	}
	if capture.Learn && r.Canceled {
		r.Learning = "interrupted"
		r.Notes = append(r.Notes, "Learning was skipped for the interrupted scan.")
	}
	phase := time.Now()
	r.Baselines, r.Results = baseline.assess(g, capture.Regime, r.Conflicts)
	r.Metrics.BaselineMicros = time.Since(phase).Microseconds()
	for _, s := range baseline.Series {
		r.Metrics.BaselineSamples += len(s.Samples)
	}
	phase = time.Now()
	r.Reputation = catalog.assess(g, files, learn)
	r.Metrics.ReputationMicros = time.Since(phase).Microseconds()
	phase = time.Now()
	r.Results = append(r.Results, rootCauses(g)...)
	if learn && len(capture.storageHistory) > 0 {
		r.Results = append(r.Results, growingMediaErrors(g, capture.storageHistory)...)
	}
	r.Metrics.RootMicros = time.Since(phase).Microseconds()
	phase = time.Now()
	rules := Rules()
	if err := ValidateRules(rules); err != nil {
		r.Notes = append(r.Notes, err.Error())
	} else {
		r.Results = append(r.Results, evaluateRules(g, r.Reputation, rules, r.Conflicts)...)
	}
	r.Metrics.RuleMicros = time.Since(phase).Microseconds()
	for _, o := range g.Observations {
		if o.Field == "diagnostic.filesystem_dirty" && usable(o) && o.Value.Bool != nil && *o.Value.Bool {
			warning := newResult(g, o.Entity, "volume-dirty-v1", "health", "Windows reports the volume dirty flag", 1, record.ID)
			warning.Status, warning.Summary, warning.Severity = "WARNING", "Filesystem status needs review", "low"
			warning.Explanation = "Windows marked the volume dirty at collection time."
			warning.Next = "Inspect the volume and storage events using read-only diagnostics."
			warning.Confidence, warning.Witnesses = assess([]Observation{o}, nil, nil)
			r.Results = append(r.Results, warning)
		}
	}
	slices.SortFunc(r.Results, func(a, b Result) int {
		return cmp.Or(cmp.Compare(resultOrder(a.Status), resultOrder(b.Status)), cmp.Compare(a.Category, b.Category), cmp.Compare(a.ID, b.ID))
	})
	if len(r.Results) > MaxResults {
		r.Notes = append(r.Notes, fmt.Sprintf("%d results omitted by the result cap.", len(r.Results)-MaxResults))
		r.Results = r.Results[:MaxResults]
	}
	r.Health = "No warnings in the observed health scope"
	var checkCount int
	for _, c := range record.Checks {
		if c.CheckID == "security.processes" || c.CheckID == "startup.services" || c.CheckID == "startup.tasks" || c.CheckID == "startup.registry" {
			continue
		}
		checkCount++
		if c.Status == scan.Warning || c.Status == scan.Error {
			r.Health = "Health check warnings were recorded"
			break
		}
	}
	switch {
	case checkCount == 0 || r.Canceled:
		r.Health = "Insufficient health coverage"
	case slices.ContainsFunc(r.Results, func(r Result) bool {
		return r.Category != "security" && (r.Status == "WARNING" || r.Status == "CANDIDATE")
	}):
		r.Health = "Health observations need review"
	case r.Health == "No warnings in the observed health scope" && r.Coverage.Missing+r.Coverage.Denied+r.Coverage.Stale+r.Coverage.Omitted > 0:
		r.Health = "Partial health coverage"
	}
	r.Metrics.TotalMicros = time.Since(start).Microseconds()
	return r
}

func growingMediaErrors(graph Graph, history []Observation) []Result {
	const field = "hardware.storage.media_errors"
	past := map[string]Observation{}
	for _, observation := range history {
		if observation.Field == field && usable(observation) && observation.Entity.Quality == "exact" && observation.Provider == "PV17" {
			prior := past[observation.Entity.key()]
			if observation.At.After(prior.At) {
				past[observation.Entity.key()] = observation
			}
		}
	}
	var results []Result
	for _, observation := range graph.Observations {
		if observation.Field != field || !usable(observation) || observation.Entity.Quality != "exact" || observation.Provider != "PV17" {
			continue
		}
		prior := past[observation.Entity.key()]
		if !usable(prior) || !observation.At.After(prior.At) || observation.At.Sub(prior.At) > 7*24*time.Hour {
			continue
		}
		before, beforeOK := evidence.HardwareCounter(prior.Value.Text)
		after, afterOK := evidence.HardwareCounter(observation.Value.Text)
		if !beforeOK || !afterOK || after.Cmp(before) <= 0 {
			continue
		}
		result := newResult(graph, observation.Entity, "nvme-media-growth-v1", "health", "NVMe media error count increased", 1, prior.Snapshot)
		result.Status, result.Severity, result.Summary = "WARNING", "medium", "NVMe media error count increased"
		result.Explanation = fmt.Sprintf("The same drive reported %s errors at %s and %s errors at %s.",
			before, prior.At.Format(time.RFC3339), after, observation.At.Format(time.RFC3339))
		result.Confidence, result.Witnesses = assess([]Observation{observation}, nil, nil)
		results = append(results, result)
	}
	return results
}

func resultOrder(status string) int {
	switch status {
	case "FINDING":
		return 0
	case "WARNING":
		return 1
	case "CANDIDATE":
		return 2
	case "ABSTAIN":
		return 3
	default:
		return 4
	}
}
