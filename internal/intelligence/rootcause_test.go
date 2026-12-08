// SPDX-License-Identifier: GPL-3.0-only

package intelligence

import (
	"fmt"
	"testing"
	"time"

	"nacht/internal/evidence"
)

func BenchmarkIntelligenceRootCause(b *testing.B) {
	window := Window{epoch, epoch.Add(time.Minute)}
	facts := make([]Observation, 0, 512)
	for i := range 256 {
		ev := Entity{Kind: "event", ID: fmt.Sprint(i), Quality: "exact"}
		facts = append(facts, fixture("event.classification", "windows-event-log", ev, Text("unattributed_restart")),
			fixture("event.bugcheck_code", "windows-event-log", ev, Unsigned(100)))
	}
	graph := NewGraph("scan", window, facts, nil)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rootCauses(graph)
	}
}

func TestRootCauseAbstainsForSingleRestartAndConflictingCode(t *testing.T) {
	ev := Entity{Kind: "event", ID: "restart", Quality: "exact"}
	o := fixture("event.classification", "PV05-failures", ev, Text("unattributed_restart"))
	g := NewGraph("scan", fixtureWindow, []Observation{o}, nil)
	r := rootCauses(g)
	if len(r) != 1 || r[0].Status != "ABSTAIN" || len(r[0].Alternatives) < 2 {
		t.Fatal(r)
	}
	b := fixture("event.bugcheck_code", "windows-event-log", ev, Unsigned(100))
	g = NewGraph("scan", fixtureWindow, []Observation{o, b}, nil)
	r = rootCauses(g)
	if r[0].Status != "CANDIDATE" || r[0].Confidence.Level != "moderate" {
		t.Fatal(r)
	}
	c := fixture("event.bugcheck_code", "other", ev, Unsigned(101))
	g = NewGraph("scan", fixtureWindow, []Observation{o, b, c}, nil)
	r = rootCauses(g)
	if r[0].Status != "ABSTAIN" || len(r[0].Witnesses.Contradicting) == 0 {
		t.Fatal(r)
	}
}

func TestRootCauseExactTargetBootOrderingAndGap(t *testing.T) {
	for _, test := range []struct {
		name, device, boot string
		lag                time.Duration
		want               string
	}{
		{"same", "adapter-a", "boot-a", time.Minute, "CANDIDATE"},
		{"wrong-device", "adapter-b", "boot-a", time.Minute, "ABSTAIN"},
		{"different-boot", "adapter-a", "boot-b", time.Minute, "ABSTAIN"},
		{"different-process-instance", "process-b", "boot-a", time.Minute, "ABSTAIN"},
		{"outside-window", "adapter-a", "boot-a", 3 * time.Minute, "ABSTAIN"},
	} {
		t.Run(test.name, func(t *testing.T) {
			a := Entity{Kind: "event", ID: "whea", Quality: "exact", Boot: "boot-a"}
			b := Entity{Kind: "event", ID: "tdr", Quality: "exact", Boot: test.boot}
			x := fixture("event.classification", "PV05-failures", a, Text("hardware_error_report"))
			y := fixture("event.classification", "PV05-failures", b, Text("display_recovery"))
			window := Window{epoch, epoch.Add(5 * time.Minute)}
			x.Window, y.Window, y.At = window, window, epoch.Add(test.lag)
			y.Collected = y.At
			edges := []Edge{
				{From: a, To: Entity{Kind: "adapter", ID: "adapter-a", Quality: "exact", Boot: "boot-a"}, Kind: "event_affected_entity", Snapshot: "scan", Status: evidence.Linked, Window: window, Provenance: "fixture"},
				{From: b, To: Entity{Kind: "adapter", ID: test.device, Quality: "exact", Boot: test.boot}, Kind: "event_affected_entity", Snapshot: "scan", Status: evidence.Linked, Window: window, Provenance: "fixture"},
			}
			out := rootCauses(NewGraph("scan", window, []Observation{x, y}, edges))
			if len(out) != 2 || out[0].Status != test.want || !out[0].Window.End.Equal(y.At) {
				t.Fatal(out)
			}
		})
	}
}
