// SPDX-License-Identifier: GPL-3.0-only

package intelligence

import (
	"fmt"
	"testing"
	"time"

	"nacht/internal/evidence"
)

var epoch = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
var fixtureWindow = Window{epoch, epoch.Add(time.Minute)}

func fixture(field, provider string, e Entity, v Value) Observation {
	return Observation{Snapshot: "scan", Provider: provider, Scope: "fixture", Entity: e, Field: field, At: epoch,
		Collected: epoch, Window: fixtureWindow, State: evidence.Observed, Value: &v, Reliability: "direct"}
}

func TestEvidenceWrappersAndTypedUncertainty(t *testing.T) {
	o := fixture("state", "PV05-wrapper", host, Boolean(true))
	copy := o
	copy.Provider = "windows-event-log"
	counter := o
	counter.Provider = "independent-source"
	f := Boolean(false)
	counter.Value = &f
	denied := fixture("required", "denied", host, Boolean(false))
	denied.State, denied.Reason = evidence.Missing, evidence.Restricted
	stale := fixture("old", "old", host, Boolean(true))
	stale.Collected = epoch.Add(-time.Second)
	noTime := fixture("no-time", "unknown", host, Boolean(true))
	noTime.At = time.Time{}
	other := fixture("unrelated-scan", "other", host, Boolean(true))
	other.Snapshot = "other"
	g := NewGraph("scan", fixtureWindow, []Observation{o, copy, counter, denied, stale, noTime, other}, nil)
	if len(g.Observations) != 5 || len(Conflicts(g)) != 1 || g.Omitted != 1 {
		t.Fatalf("%+v", g)
	}
	for _, x := range g.Observations {
		switch x.Field {
		case "required":
			c, w := assess([]Observation{x}, nil, nil)
			if c.Level != "insufficient" || len(w.Denied) != 1 || x.Value != nil {
				t.Fatal(c, w, x)
			}
		case "old":
			if x.State != evidence.Outdated || x.Value != nil {
				t.Fatal(x)
			}
		case "no-time":
			if x.Reason != evidence.WindowInsufficient || x.Value != nil {
				t.Fatal(x)
			}
		}
	}
}

func TestEvidenceDoesNotJoinReusedIdentifiers(t *testing.T) {
	a := evidence.NewProcessIdentity(42, epoch, "boot-a")
	b := evidence.NewProcessIdentity(42, epoch.Add(time.Second), "boot-a")
	c := evidence.NewProcessIdentity(42, epoch, "boot-b")
	entities := []Entity{processEntity(&a), processEntity(&b), processEntity(&c),
		{Kind: "file", ID: "file-id-replaced", Quality: "exact"}, {Kind: "file", ID: "file-id-original", Quality: "exact"}}
	var facts []Observation
	for i, entity := range entities {
		facts = append(facts, fixture("display_name", "source", entity, Text("same")), fixture("running", "source", entity, Boolean(i%2 == 0)))
	}
	other := facts[1]
	other.Provider = "other"
	v := Boolean(false)
	other.Value = &v
	other.Window = Window{epoch.Add(time.Minute + time.Second), epoch.Add(2 * time.Minute)}
	other.At = other.Window.Start
	g := NewGraph("scan", fixtureWindow, append(facts, other), nil)
	if len(g.Nodes) != 5 || len(Conflicts(g)) != 0 {
		t.Fatal(g.Nodes, Conflicts(g))
	}
}

func TestGraphBoundsAndUnverifiedEdges(t *testing.T) {
	facts := make([]Observation, MaxObservations*3)
	for i := range facts {
		facts[i] = fixture(fmt.Sprintf("test-%d", i), "source", host, Unsigned(uint64(i)))
	}
	target := Entity{Kind: "device", ID: "display-driver", Quality: "scoped"}
	g := NewGraph("scan", fixtureWindow, facts, []Edge{{From: host, To: target, Snapshot: "scan", Status: evidence.Linked, Window: fixtureWindow, Provenance: "fixture"}})
	if len(g.Observations) != MaxObservations || g.Omitted != 2*MaxObservations || len(g.Edges) != 1 || g.Edges[0].Status != evidence.Unresolved {
		t.Fatal(len(g.Observations), g.Omitted, g.Edges)
	}
}
