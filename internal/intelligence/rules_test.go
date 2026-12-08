// SPDX-License-Identifier: GPL-3.0-only

package intelligence

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"nacht/internal/evidence"
)

func securityFixture(scope, signature string, enabled bool, missing evidence.Reason, contradictory bool) (Graph, []Reputation) {
	owner := Entity{Kind: scope, ID: "target", Quality: "exact"}
	file := Entity{Kind: "file", ID: "test", Quality: "exact"}
	dig := strings.Repeat("a", 64)
	digest := fixture("file.sha256", "win32-file-handle", file, Text(dig))
	sig := fixture("file.signature", "windows-authenticode", file, Text(signature))
	flag := fixture("security.enabled", "configuration", owner, Boolean(enabled))
	path := fixture("security.target", "configuration", owner, Text("private-path-identity"))
	if missing != "" {
		sig.State, sig.Reason = evidence.Missing, missing
	}
	facts := []Observation{digest, sig, flag, path}
	if contradictory {
		facts = append(facts, fixture("file.signature", "independent", file, Text("valid")))
	}
	graph := NewGraph("scan", fixtureWindow, facts, []Edge{{From: owner, To: file, Kind: "configured_executable", Status: evidence.Linked,
		Snapshot: "scan", Provenance: "configuration", Window: Window{epoch, epoch}}})
	var current string
	for _, obs := range graph.Observations {
		if obs.Field == "file.sha256" {
			current = obs.ID
		}
	}
	return graph, []Reputation{{Owner: owner, Entity: file, Observed: epoch, Signature: signature, Digest: dig, Current: current, Change: "content_changed",
		Previous: &CatalogEntry{Digest: strings.Repeat("b", 64), At: epoch.Add(-time.Hour), File: file, Source: "win32-file-handle"}}}
}

func TestDefensiveRulesGateFindingsOnCompleteContradictionFreeEvidence(t *testing.T) {
	rules := Rules()
	if err := ValidateRules(rules); err != nil {
		t.Fatal(err)
	}
	for _, rule := range rules {
		t.Run(rule.ID, func(t *testing.T) {
			for _, test := range []struct {
				name, signature, status string
				enabled, conflict       bool
				reason                  evidence.Reason
			}{
				{"confirmed-digest-mismatch", "digest_mismatch", "FINDING", true, false, ""},
				{"benign-unsigned", "unsigned", "OBSERVATION", true, false, ""},
				{"valid", "valid", "OBSERVATION", true, false, ""},
				{"disabled", "digest_mismatch", "OBSERVATION", false, false, ""},
				{"denied", "digest_mismatch", "ABSTAIN", true, false, evidence.Restricted},
				{"stale", "digest_mismatch", "ABSTAIN", true, false, evidence.Stale},
				{"conflicting", "digest_mismatch", "ABSTAIN", true, true, ""},
			} {
				t.Run(test.name, func(t *testing.T) {
					graph, reputation := securityFixture(rule.Scope, test.signature, test.enabled, test.reason, test.conflict)
					r := evaluateRules(graph, reputation, []Rule{rule}, Conflicts(graph))[0]
					if r.Status != test.status || r.Algorithm != rule.ID || r.Version != rule.Version || r.Explanation == "" || r.Next == "" {
						t.Fatalf("%+v", r)
					}
					if (r.Severity == "medium") != (r.Status == "FINDING") {
						t.Fatal(r.Severity)
					}
				})
			}
			g, reps := securityFixture(rule.Scope, "digest_mismatch", true, "", false)
			reps[0].Previous = nil
			if got := evaluateRules(g, reps, []Rule{rule}, nil)[0]; got.Status != "ABSTAIN" {
				t.Fatal(got)
			}
			g, reps = securityFixture(rule.Scope, "digest_mismatch", true, "", false)
			reps[0].Previous.Digest = reps[0].Digest
			if got := evaluateRules(g, reps, []Rule{rule}, nil)[0]; got.Status != "OBSERVATION" {
				t.Fatal(got)
			}
			g, reps = securityFixture(rule.Scope, "digest_mismatch", true, "", false)
			reps[0].Previous.At = g.Window.Start
			if got := evaluateRules(g, reps, []Rule{rule}, nil)[0]; got.Status != "ABSTAIN" {
				t.Fatal(got)
			}
			g, reps = securityFixture(rule.Scope, "digest_mismatch", true, "", false)
			for _, o := range g.Observations {
				if o.Field == "security.target" {
					reps[0].Current = o.ID
				}
			}
			if got := evaluateRules(g, reps, []Rule{rule}, nil)[0]; got.Status != "ABSTAIN" {
				t.Fatal(got)
			}
		})
	}
	rules[0].Version = 2
	if ValidateRules(rules) == nil {
		t.Fatal("unknown rule version was accepted")
	}
	rules = Rules()
	rules[0].Required = []string{"execute"}
	if ValidateRules(rules) == nil {
		t.Fatal("arbitrary predicate was accepted")
	}
}

func BenchmarkIntelligenceEvidence(b *testing.B) {
	facts := make([]Observation, MaxObservations)
	for i := range facts {
		facts[i] = fixture("diagnostic.volume", fmt.Sprintf("provider-%d", i%3), Entity{Kind: "volume", ID: fmt.Sprint(i), Quality: "exact"}, Unsigned(uint64(i)))
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Conflicts(NewGraph("scan", fixtureWindow, facts, nil))
	}
}

func BenchmarkIntelligenceRules(b *testing.B) {
	g, reps := securityFixture("service", "digest_mismatch", true, "", false)
	for i := 0; i < MaxObservations-len(g.Observations); i++ {
		o := fixture("diagnostic.test", "provider", Entity{Kind: "file", ID: fmt.Sprint(i), Quality: "exact"}, Unsigned(uint64(i)))
		o.ID = token(fmt.Sprint(i))
		g.Observations = append(g.Observations, o)
	}
	rules := Rules()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		evaluateRules(g, reps, rules, nil)
	}
}
