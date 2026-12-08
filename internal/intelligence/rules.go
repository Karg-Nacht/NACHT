// SPDX-License-Identifier: GPL-3.0-only

package intelligence

import (
	"cmp"
	"errors"
	"slices"
	"strings"
	"time"

	"nacht/internal/evidence"
)

const RuleSchema = "nacht.intelligence-rule.v1"

type Rule struct {
	Schema        string   `json:"schema"`
	ID            string   `json:"id"`
	Version       int      `json:"version"`
	Scope         string   `json:"entity_scope"`
	Title         string   `json:"title"`
	Severity      string   `json:"severity"`
	Required      []string `json:"required_evidence"`
	Supporting    []string `json:"supporting_evidence"`
	Counter       []string `json:"contradicting_evidence"`
	WindowSeconds int      `json:"maximum_configuration_to_inspection_seconds"`
	MinConfidence string   `json:"minimum_confidence"`
	Explanation   string   `json:"explanation"`
	Next          string   `json:"next_diagnostic_step"`
	Reference     string   `json:"classification_reference"`
}

func rule(id, kind, title, reference string) Rule {
	return Rule{Schema: RuleSchema, ID: id, Version: 1, Scope: kind, Title: title, Severity: "medium",
		Required:      []string{"security.enabled", "security.target", "file.sha256", "file.signature", "prior_exact_digest"},
		Supporting:    []string{"verified_configured_executable", "different_digest", "authenticode_digest_mismatch"},
		Counter:       []string{"conflicting_exact_evidence", "verified_disabled", "unchanged_digest", "signature_without_digest_mismatch"},
		WindowSeconds: 5, MinConfidence: "high",
		Explanation: "A local enabled launch configuration points to a file whose content changed since the preceding exact observation and now disagrees with its Authenticode digest.",
		Next:        "Inspect the configured executable and compare its digest with an original copy from the publisher.",
		Reference:   reference}
}

func Rules() []Rule {
	return []Rule{
		rule("NACHT-BEH-001", "service", "Changed service executable has a signature digest mismatch", "ATT&CK T1543.003"),
		rule("NACHT-BEH-002", "task-action", "Changed scheduled task executable has a signature digest mismatch", "ATT&CK T1053.005"),
		rule("NACHT-BEH-003", "startup", "Changed startup executable has a signature digest mismatch", "ATT&CK T1547.001"),
	}
}

// Validation accepts only supported semantics. Historical results carry the
// rule version used at evaluation and are never reevaluated on load.
func ValidateRules(rules []Rule) error {
	if len(rules) > 32 {
		return errors.New("rule catalog exceeds limit")
	}
	seen := map[string]bool{}
	for _, r := range rules {
		want := rule(r.ID, r.Scope, r.Title, r.Reference)
		if r.Schema != RuleSchema || r.Version != 1 || !strings.HasPrefix(r.ID, "NACHT-BEH-") || len(r.ID) != 13 ||
			!isHex(strings.TrimPrefix(r.ID, "NACHT-BEH-"), 3) || seen[r.ID] ||
			!slices.Contains([]string{"service", "task-action", "startup"}, r.Scope) ||
			r.Title == "" || len(r.Title) > 120 || len(r.Reference) > 80 || r.Severity != want.Severity ||
			r.WindowSeconds != want.WindowSeconds || r.MinConfidence != want.MinConfidence ||
			!slices.Equal(r.Required, want.Required) || !slices.Equal(r.Supporting, want.Supporting) ||
			!slices.Equal(r.Counter, want.Counter) || r.Explanation != want.Explanation || r.Next != want.Next {
			return errors.New("invalid or unsupported defensive rule " + r.ID)
		}
		seen[r.ID] = true
	}
	return nil
}

type ruleKey struct {
	entity, field string
	at            time.Time
}

func evaluateRules(g Graph, reps []Reputation, rules []Rule, conflicts []Conflict) []Result {
	index := map[ruleKey][]Observation{}
	byID := map[string]Observation{}
	for _, o := range g.Observations {
		index[ruleKey{o.Entity.key(), o.Field, o.At}] = append(index[ruleKey{o.Entity.key(), o.Field, o.At}], o)
		byID[o.ID] = o
	}
	conflicting := map[string][]Observation{}
	for _, c := range conflicts {
		conflicting[c.First] = append(conflicting[c.First], byID[c.Second])
		conflicting[c.Second] = append(conflicting[c.Second], byID[c.First])
	}
	type edgeKey struct {
		owner, file string
		at          time.Time
	}
	target := map[edgeKey]Edge{}
	for _, e := range g.Edges {
		if e.Kind == "configured_executable" {
			k := edgeKey{e.From.key(), e.To.key(), e.Window.End}
			if previous, ok := target[k]; !ok || previous.Status == evidence.Linked {
				target[k] = e
			}
		}
	}
	var out []Result
	ruleSeen := map[string]bool{}
	seen := map[string]bool{}
	catalog := map[string]Rule{}
	for _, rule := range rules {
		catalog[rule.Scope] = rule
	}
	for _, rep := range reps {
		rule, ok := catalog[rep.Owner.Kind]
		if !ok {
			continue
		}
		ruleSeen[rule.ID] = true
		digest := byID[rep.Current]
		at := rep.Observed
		if !g.Window.contains(at) {
			continue
		}
		incident := g.Snapshot
		if rep.Previous != nil && rep.Change != "" {
			incident = token(rep.Previous.Digest, rep.Digest)
		}
		res := newResult(g, rep.Owner, rule.ID, "security", rule.Title, rule.Version, incident)
		if seen[res.ID] {
			continue
		}
		seen[res.ID] = true
		res.Window = Window{at, at}
		res.Next = rule.Next
		res.Status, res.Summary, res.Explanation = "ABSTAIN", "Required evidence is incomplete", "A decision requires a verified enabled target, a current file inspection, and a preceding exact digest."
		edge := target[edgeKey{rep.Owner.key(), rep.Entity.key(), at}]
		var support, counter []Observation
		var missing []string
		addField := func(entity Entity, field string) Observation {
			items := index[ruleKey{entity.key(), field, at}]
			if len(items) == 0 {
				missing = append(missing, field)
				return Observation{}
			}
			chosen := items[0]
			for _, o := range items[:min(len(items), 16)] {
				if !usable(chosen) && usable(o) {
					chosen = o
				}
			}
			support = append(support, chosen)
			for _, o := range items[:min(len(items), 16)] {
				if usable(o) && o.ID != chosen.ID && comparable(o, chosen) && !sameValue(*o.Value, *chosen.Value) {
					counter = append(counter, o)
				}
			}
			if len(items) > 16 {
				missing = append(missing, "Conflicting or excessive observations for "+field)
			}
			counter = append(counter, conflicting[chosen.ID]...)
			return chosen
		}
		enabled := addField(rep.Owner, "security.enabled")
		addField(rep.Owner, "security.target")
		signature := addField(rep.Entity, "file.signature")
		currentDigest := usable(digest) && digest.Entity == rep.Entity && digest.Field == "file.sha256" &&
			digest.At.Equal(at) && digest.Value.Text == rep.Digest && isHex(rep.Digest, 64)
		if currentDigest {
			support = append(support, digest)
			counter = append(counter, conflicting[digest.ID]...)
		} else {
			addField(rep.Entity, "file.sha256")
			missing = append(missing, "Exact current digest for the inspected target")
		}
		if edge.Status != evidence.Linked || edge.Window.End.Sub(edge.Window.Start) > time.Duration(rule.WindowSeconds)*time.Second {
			missing = append(missing, "Verified configuration-to-file binding")
		}
		if usable(enabled) && enabled.Value.Bool != nil && !*enabled.Value.Bool {
			res.Status, res.Summary, res.Explanation = "OBSERVATION", "Configured entry is disabled", "The recorded configuration does not satisfy the enabled-entry precondition."
			res.Confidence, res.Witnesses = assess([]Observation{enabled}, conflicting[enabled.ID], nil)
			if len(res.Witnesses.Contradicting) > 0 {
				res.Status, res.Summary = "ABSTAIN", "Comparable configuration evidence disagrees"
			}
		} else {
			priorDigest := rep.Previous != nil && isHex(rep.Previous.Digest, 64) &&
				rep.Previous.File.Kind == "file" && rep.Previous.File.Quality == "exact" && rep.Previous.File.ID != "" &&
				rep.Previous.Source != "" && !rep.Previous.At.IsZero() && rep.Previous.At.Before(g.Window.Start)
			if !priorDigest {
				missing = append(missing, "Preceding exact digest of the same configured target")
			}
			res.Confidence, res.Witnesses = assess(support, counter, missing)
			switch {
			case len(counter) > 0:
				res.Summary = "Comparable evidence disagrees"
				res.Explanation = "Conflicting observations prevent a defensive finding."
			case res.Confidence.Level == "insufficient":
			case usable(enabled) && enabled.Value.Bool != nil && *enabled.Value.Bool &&
				currentDigest && priorDigest && rep.Previous.Digest != rep.Digest &&
				usable(signature) && signature.Value.Text == "digest_mismatch" && res.Confidence.Level == rule.MinConfidence:
				res.Status, res.Severity = "FINDING", rule.Severity
				res.Summary, res.Explanation = "Changed file and signature digest mismatch", rule.Explanation
			default:
				res.Status, res.Summary, res.Explanation = "OBSERVATION", "Available evidence did not satisfy the rule", "A changed digest and an Authenticode digest mismatch must both be present on the same inspected target."
			}
		}
		if rep.Previous != nil {
			res.Historical = []CatalogEntry{*rep.Previous}
		}
		out = append(out, res)
	}
	for _, rule := range rules {
		if ruleSeen[rule.ID] {
			continue
		}
		r := newResult(g, host, rule.ID, "security", rule.Title, rule.Version, g.Snapshot)
		r.Status, r.Summary, r.Explanation = "ABSTAIN", "No eligible target to evaluate", "The selected observations do not contain a target with the required configuration scope."
		r.Confidence, r.Witnesses = assess(nil, nil, []string{"Eligible " + rule.Scope + " inventory"})
		out = append(out, r)
	}
	slices.SortFunc(out, func(a, b Result) int {
		return cmp.Or(cmp.Compare(securityRank(b.Status), securityRank(a.Status)), cmp.Compare(a.Algorithm, b.Algorithm), cmp.Compare(a.ID, b.ID))
	})
	return out[:min(len(out), 96)]
}

func securityRank(status string) int {
	switch status {
	case "FINDING":
		return 2
	case "ABSTAIN":
		return 1
	default:
		return 0
	}
}
