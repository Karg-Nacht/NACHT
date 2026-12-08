// SPDX-License-Identifier: GPL-3.0-only

// Package intelligence analyzes bounded, normalized local scan observations.
package intelligence

import (
	"cmp"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"nacht/internal/evidence"
)

const (
	EvidenceSchema  = "nacht.intelligence-evidence.v1"
	Schema          = "nacht.intelligence.v1"
	MaxObservations = 4096
	MaxEdges        = 1024
	MaxResults      = 256
)

type Window struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

func (w Window) valid() bool {
	return !w.Start.IsZero() && !w.End.Before(w.Start)
}

func (w Window) contains(at time.Time) bool {
	return !at.IsZero() && w.valid() && !at.Before(w.Start) && !at.After(w.End)
}

type Entity struct {
	Kind    string `json:"kind"`
	ID      string `json:"id"`
	Quality string `json:"identity_quality"`
	Boot    string `json:"boot_id,omitempty"`
}

func (e Entity) key() string { return e.Kind + "/" + e.ID + "/" + e.Boot }

type Value struct {
	Kind     string   `json:"kind"`
	Text     string   `json:"text,omitempty"`
	Number   *float64 `json:"number,omitempty"`
	Unsigned *uint64  `json:"unsigned,omitempty"`
	Bool     *bool    `json:"bool,omitempty"`
}

func Text(s string) Value     { return Value{Kind: "text", Text: s} }
func Number(n float64) Value  { return Value{Kind: "number", Number: &n} }
func Unsigned(n uint64) Value { return Value{Kind: "unsigned", Unsigned: &n} }
func Boolean(b bool) Value    { return Value{Kind: "boolean", Bool: &b} }

func sameValue(a, b Value) bool {
	if a.Kind != b.Kind {
		return false
	}
	switch a.Kind {
	case "text":
		return a.Text == b.Text
	case "number":
		return *a.Number == *b.Number
	case "unsigned":
		return *a.Unsigned == *b.Unsigned
	case "boolean":
		return *a.Bool == *b.Bool
	}
	return false
}

func (v Value) valid() bool {
	switch v.Kind {
	case "text":
		return v.Text != "" && len(v.Text) <= 160 && v.Number == nil && v.Unsigned == nil && v.Bool == nil
	case "number":
		return v.Text == "" && v.Number != nil && v.Unsigned == nil && v.Bool == nil && !math.IsNaN(*v.Number) && !math.IsInf(*v.Number, 0)
	case "unsigned":
		return v.Text == "" && v.Number == nil && v.Unsigned != nil && v.Bool == nil
	case "boolean":
		return v.Text == "" && v.Number == nil && v.Unsigned == nil && v.Bool != nil
	}
	return false
}

type Observation struct {
	ID          string          `json:"id"`
	Snapshot    string          `json:"snapshot_id"`
	Provider    string          `json:"provider_id"`
	Source      string          `json:"underlying_source"`
	Scope       string          `json:"scope"`
	Entity      Entity          `json:"entity"`
	Field       string          `json:"field"`
	Value       *Value          `json:"value,omitempty"`
	Unit        string          `json:"unit,omitempty"`
	At          time.Time       `json:"observed_at"`
	Collected   time.Time       `json:"collected_at"`
	Window      Window          `json:"window"`
	State       evidence.State  `json:"state"`
	Reason      evidence.Reason `json:"missing_reason,omitempty"`
	Freshness   string          `json:"freshness"`
	Provenance  string          `json:"provenance"`
	Reliability string          `json:"source_reliability"`
	Sensitivity string          `json:"sensitivity"`
}

type Edge struct {
	From       Entity          `json:"from"`
	To         Entity          `json:"to"`
	Kind       string          `json:"kind"`
	Snapshot   string          `json:"snapshot_id"`
	Provenance string          `json:"provenance"`
	Status     string          `json:"status"`
	Reason     evidence.Reason `json:"reason,omitempty"`
	Window     Window          `json:"window"`
}

type Graph struct {
	Schema       string        `json:"schema"`
	Snapshot     string        `json:"snapshot_id"`
	Window       Window        `json:"collection_window"`
	Nodes        []Entity      `json:"nodes"`
	Edges        []Edge        `json:"edges"`
	Observations []Observation `json:"observations"`
	Omitted      int           `json:"omitted"`
}

func token(parts ...string) string {
	data, _ := json.Marshal(parts)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:16])
}

// PrivateID associates local objects without retaining the identifying text.
func PrivateID(key []byte, kind, value string) string {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(kind + "\x00" + strings.ToUpper(value)))
	return kind + "-" + hex.EncodeToString(mac.Sum(nil)[:16])
}

func sourceFamily(provider string) string {
	switch {
	case provider == "windows-event-log" || provider == "PV05" || strings.HasPrefix(provider, "PV05-"):
		return "windows-event-log"
	case provider == "PV17":
		return "windows-storage-ioctl"
	case provider == "PV02":
		return "windows-service-control-manager"
	case provider == "PV03":
		return "windows-task-scheduler"
	case provider == "PV09":
		return "windows-performance-information"
	case provider == "PV14":
		return "dxgi"
	case provider == "PV07":
		return "windows-pdh"
	default:
		return provider
	}
}

func NewGraph(snapshot string, window Window, observations []Observation, edges []Edge) Graph {
	g := Graph{Schema: EvidenceSchema, Snapshot: snapshot, Window: window,
		Nodes: []Entity{}, Edges: []Edge{}, Observations: []Observation{}}
	// The input work cap also bounds processing when many rows are duplicates.
	const inputLimit = MaxObservations * 2
	g.Omitted += max(0, len(observations)-inputLimit)
	byID := make(map[string]Observation)
	for _, o := range observations[:min(inputLimit, len(observations))] {
		if o.Snapshot != snapshot || o.Entity.ID == "" || o.Provider == "" || o.Field == "" {
			g.Omitted++
			continue
		}
		if o.Source == "" {
			o.Source = sourceFamily(o.Provider)
		}
		o.Freshness = "current"
		switch {
		case o.State == evidence.Outdated || o.Reason == evidence.Stale || !o.Collected.IsZero() && !window.contains(o.Collected):
			o.Freshness, o.State, o.Reason = "stale", evidence.Outdated, evidence.Stale
		case !o.Window.contains(o.At) || o.Collected.IsZero() || o.At.After(o.Collected) || o.Window.End.After(window.End):
			o.Freshness = "unknown"
			if !o.Reason.Valid() {
				o.State, o.Reason = evidence.Missing, evidence.WindowInsufficient
			}
		}
		if o.State == evidence.Observed && (o.Value == nil || !o.Value.valid()) {
			o.State, o.Reason = evidence.Missing, evidence.Malformed
		}
		if o.State != evidence.Observed {
			o.Value = nil
		}
		value, _ := json.Marshal(o.Value)
		o.ID = token(o.Snapshot, o.Source, o.Entity.key(), o.Field, o.Scope, o.Unit, o.At.UTC().Format(time.RFC3339Nano),
			o.Window.Start.UTC().Format(time.RFC3339Nano), o.Window.End.UTC().Format(time.RFC3339Nano), string(o.State), string(o.Reason), string(value))
		// Different providers in the same source family supply at most one copy of this exact fact.
		old, exists := byID[o.ID]
		if !exists || o.Provider < old.Provider {
			byID[o.ID] = o
		}
	}
	for _, o := range byID {
		g.Observations = append(g.Observations, o)
	}
	slices.SortFunc(g.Observations, func(a, b Observation) int {
		return cmp.Or(cmp.Compare(priority(a.Field), priority(b.Field)), cmp.Compare(a.Field, b.Field), cmp.Compare(a.ID, b.ID))
	})
	g.Omitted += max(0, len(g.Observations)-MaxObservations)
	g.Observations = g.Observations[:min(len(g.Observations), MaxObservations)]
	nodes := map[string]Entity{}
	for _, o := range g.Observations {
		nodes[o.Entity.key()] = o.Entity
	}

	g.Omitted += max(0, len(edges)-MaxEdges*2)
	seen := map[Edge]bool{}
	for _, e := range edges[:min(len(edges), MaxEdges*2)] {
		if e.Snapshot != snapshot || e.Provenance == "" || e.From.ID == "" || !e.Window.valid() || e.Window.End.After(window.End) {
			g.Omitted++
			continue
		}
		if e.Status == evidence.Linked && (e.To.ID == "" || e.From.Quality != "exact" || e.To.Quality != "exact") {
			e.Status, e.Reason = evidence.Unresolved, evidence.WindowInsufficient
		}
		if !seen[e] {
			g.Edges = append(g.Edges, e)
			seen[e] = true
		}
	}
	slices.SortFunc(g.Edges, func(a, b Edge) int {
		return cmp.Or(cmp.Compare(edgePriority(a.Kind), edgePriority(b.Kind)), cmp.Compare(a.From.key(), b.From.key()), cmp.Compare(a.To.key(), b.To.key()),
			cmp.Compare(a.Kind, b.Kind), a.Window.Start.Compare(b.Window.Start), a.Window.End.Compare(b.Window.End),
			cmp.Compare(a.Provenance, b.Provenance), cmp.Compare(a.Status, b.Status), cmp.Compare(a.Reason, b.Reason))
	})
	g.Omitted += max(0, len(g.Edges)-MaxEdges)
	g.Edges = g.Edges[:min(len(g.Edges), MaxEdges)]
	for _, e := range g.Edges {
		nodes[e.From.key()] = e.From
		if e.To.ID != "" {
			nodes[e.To.key()] = e.To
		}
	}
	for _, node := range nodes {
		g.Nodes = append(g.Nodes, node)
	}
	slices.SortFunc(g.Nodes, func(a, b Entity) int { return cmp.Compare(a.key(), b.key()) })
	return g
}

func edgePriority(kind string) int {
	switch kind {
	case "configured_executable", "task_action", "event_affected_entity", "volume_extent":
		return 0
	case "process_creation", "event_reports_entity", "endpoint_owner", "msi_registry_registration", "package_family":
		return 1
	default:
		return 2
	}
}

func priority(field string) int {
	switch {
	case strings.HasPrefix(field, "baseline."), strings.HasPrefix(field, "event."), field == "file.sha256", field == "file.signature", strings.HasPrefix(field, "security."):
		return 0
	case strings.HasPrefix(field, "coverage."):
		return 1
	default:
		return 2
	}
}

type Confidence struct {
	Level   string   `json:"level"`
	Reasons []string `json:"reasons"`
}

type Witnesses struct {
	Supporting    []string `json:"supporting,omitempty"`
	Contradicting []string `json:"contradicting,omitempty"`
	Neutral       []string `json:"neutral,omitempty"`
	Missing       []string `json:"missing,omitempty"`
	Stale         []string `json:"stale,omitempty"`
	Denied        []string `json:"denied,omitempty"`
}

func usable(o Observation) bool {
	return o.State == evidence.Observed && o.Freshness == "current" && o.Value != nil
}

func assess(support, counter []Observation, missing []string) (Confidence, Witnesses) {
	var w Witnesses
	w.Missing = slices.Clone(missing)
	sources := map[string]bool{}
	exact, direct := true, true
	for index, list := range [][]Observation{support, counter} {
		for _, o := range list {
			switch {
			case o.Reason == evidence.Restricted:
				w.Denied = append(w.Denied, o.ID)
			case o.State == evidence.Outdated:
				w.Stale = append(w.Stale, o.ID)
			case !usable(o):
				w.Missing = append(w.Missing, o.ID)
			default:
				if index == 0 {
					w.Supporting = append(w.Supporting, o.ID)
					sources[o.Source] = true
					exact = exact && o.Entity.Quality == "exact"
					direct = direct && o.Reliability == "direct"
				} else {
					w.Contradicting = append(w.Contradicting, o.ID)
				}
			}
		}
	}
	reasons := []string{fmt.Sprintf("%d independent source families", len(sources))}
	if !exact {
		reasons = append(reasons, "Entity attribution is limited.")
	}
	if !direct {
		reasons = append(reasons, "At least one source is indirect.")
	}
	if len(w.Contradicting) > 0 {
		reasons = append(reasons, "Comparable evidence disagrees.")
	}
	var level string
	switch {
	case len(w.Missing)+len(w.Stale)+len(w.Denied) > 0:
		level = "insufficient"
		reasons = append(reasons, "Required evidence is unavailable or outside its collection window.")
	case len(sources) == 0:
		level = "insufficient"
	case len(w.Contradicting) > 0 || !exact:
		level = "low"
	case len(sources) >= 2 && direct:
		level = "high"
	default:
		level = "moderate"
	}
	return Confidence{level, reasons}, w
}

type Result struct {
	ID             string         `json:"id"`
	Category       string         `json:"category"`
	Title          string         `json:"title"`
	Summary        string         `json:"summary"`
	Status         string         `json:"status"`
	Severity       string         `json:"severity"`
	Entity         Entity         `json:"entity"`
	Window         Window         `json:"window"`
	Confidence     Confidence     `json:"confidence"`
	Witnesses      Witnesses      `json:"evidence"`
	Explanation    string         `json:"explanation"`
	Next           string         `json:"next_diagnostic_step,omitempty"`
	Algorithm      string         `json:"algorithm"`
	Version        int            `json:"algorithm_version"`
	EvidenceSchema string         `json:"evidence_schema"`
	At             time.Time      `json:"evaluated_at"`
	Alternatives   []string       `json:"alternatives,omitempty"`
	Historical     []CatalogEntry `json:"historical_evidence,omitempty"`
}

func newResult(g Graph, entity Entity, algorithm, category, title string, version int, incident string) Result {
	return Result{ID: token(algorithm, entity.key(), incident), Category: category, Title: title, Severity: "info",
		Entity: entity, Window: g.Window, Algorithm: algorithm, Version: version, EvidenceSchema: EvidenceSchema, At: g.Window.End}
}

// comparable requires equivalent semantics and overlapping windows. Point
// observations are comparable only at the same instant.
func comparable(a, b Observation) bool {
	return a.Snapshot == b.Snapshot && a.Entity.Quality == "exact" && b.Entity.Quality == "exact" &&
		a.Entity.key() == b.Entity.key() && a.Scope == b.Scope && a.Field == b.Field && a.Unit == b.Unit &&
		usable(a) && usable(b) && a.Value.Kind == b.Value.Kind &&
		!a.Window.End.Before(b.Window.Start) && !b.Window.End.Before(a.Window.Start)
}
