// SPDX-License-Identifier: GPL-3.0-only

package evidence

import (
	"testing"
	"time"
)

func TestSyntheticEndpointBinding(t *testing.T) {
	epoch := time.Date(2026, 12, 5, 6, 0, 0, 0, time.UTC)
	const pid = 4000
	instance := NewProcessIdentity(pid, epoch, "{00000000-0000-0000-0000-000000000001}")
	reused := NewProcessIdentity(pid, epoch.Add(10*time.Second), instance.Boot)
	rebooted := NewProcessIdentity(pid, epoch, "{00000000-0000-0000-0000-000000000002}")
	if instance.ID == reused.ID || instance.ID == rebooted.ID || instance != NewProcessIdentity(pid, epoch, instance.Boot) {
		t.Fatal("identity must be deterministic and distinguish reuse and reboots")
	}
	at := func(seconds int) time.Time { return epoch.Add(time.Duration(seconds) * time.Second) }
	bound := at(2)
	base := EndpointObservation{PID: pid, Start: at(4), End: at(5), BoundAt: &bound}
	before := ProcessObservation{PID: pid, Identity: &instance, Observed: at(3)}
	after := ProcessObservation{PID: pid, Identity: &instance, Observed: at(6)}
	for _, tc := range []struct {
		name          string
		row           EndpointObservation
		before, after ProcessObservation
		status        string
		reason        Reason
	}{
		{"verified", base, before, after, Linked, ""},
		{"reuse between snapshots", base, before, ProcessObservation{PID: pid, Identity: &reused, Observed: at(11)}, Ambiguous, Partial},
		{"old endpoint survives reuse", base, ProcessObservation{PID: pid, Identity: &reused, Observed: at(12)}, ProcessObservation{PID: pid, Identity: &reused, Observed: at(13)}, Ambiguous, Stale},
		{"exit or disappearing owner", base, before, ProcessObservation{PID: pid, Reason: ObjectAbsent}, Unresolved, ObjectAbsent},
		{"missing pre-observation", base, ProcessObservation{}, after, Unresolved, ObjectAbsent},
		{"access denied", base, before, ProcessObservation{PID: pid, Reason: Restricted}, Unresolved, Restricted},
		{"snapshot outside interval", base, after, after, Unresolved, WindowInsufficient},
		{"PID only table", EndpointObservation{PID: pid, Start: at(4), End: at(5)}, before, after, Unresolved, WindowInsufficient},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := BindEndpoint(tc.row, tc.before, tc.after)
			if got.Status != tc.status || got.Reason != tc.reason || (got.Process != nil) != (tc.status == Linked) {
				t.Fatalf("got %+v", got)
			}
		})
	}
}

func TestSyntheticEventRelationship(t *testing.T) {
	at := time.Date(2026, 12, 5, 6, 0, 0, 0, time.UTC)
	p := NewProcessIdentity(7, at, "fixture-boot")
	other := NewProcessIdentity(7, at.Add(20*time.Millisecond), p.Boot)
	later := NewProcessIdentity(7, at.Add(3*time.Second), p.Boot)
	snapshot := func(i *ProcessIdentity) *ProcessSnapshot {
		return &ProcessSnapshot{Rows: []ProcessObservation{{PID: 7, Identity: i, Observed: at.Add(4 * time.Second)}}}
	}
	create := EventRecord{Identity: "fixture-4688", Created: at.Add(200 * time.Millisecond),
		Interpretation: "process_created", LocalOrigin: true, Data: map[string]uint32{"NewProcessId": 7}}
	emitter := uint32(7)
	header := EventRecord{Identity: "fixture-header", Created: create.Created, ExecutionPID: &emitter}
	if links := LinkEvents([]EventRecord{header}, snapshot(&p)); len(links) != 0 {
		t.Fatalf("emitter PID must stay unlinked: %+v", links)
	}
	got := LinkEvents([]EventRecord{create}, snapshot(&p), snapshot(&p), snapshot(&later))
	if len(got) != 1 || got[0].Process != p.ID || got[0].Status != "supported" || *got[0].DeltaMS != 200 {
		t.Fatalf("unexpected link: %+v", got)
	}
	got = LinkEvents([]EventRecord{create}, snapshot(&later))
	if got[0].Status != Unresolved || got[0].Reason != WindowInsufficient {
		t.Fatalf("reused PID produced a relationship: %+v", got)
	}
	got = LinkEvents([]EventRecord{create}, snapshot(&p), snapshot(&other))
	if got[0].Status != Ambiguous || got[0].Process != "" || len(got[0].Candidates) != 2 {
		t.Fatalf("conflict was lost: %+v", got)
	}
	create.LocalOrigin = false
	got = LinkEvents([]EventRecord{create}, snapshot(&p))
	if got[0].Status != Unresolved {
		t.Fatalf("foreign record linked: %+v", got)
	}
}
