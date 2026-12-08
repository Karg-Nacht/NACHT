// SPDX-License-Identifier: GPL-3.0-only

package intelligence

import (
	"testing"
	"time"

	"nacht/internal/evidence"
	"nacht/internal/scan"
)

func TestWave041DeviceAttribution(t *testing.T) {
	const gpu1, gpu2 = "0000:01:00.0/10de:2204", "0000:02:00.0/10de:2204"
	at := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	stamp := func(d time.Duration) string { return at.Add(d).Format(time.RFC3339Nano) }
	device := func(instance, pci, arrival string) evidence.DiagnosticRow {
		return evidence.DiagnosticRow{Entity: instance + "-pseudonym", DeviceInstance: instance, Values: map[string]string{
			"kind": "device_node", "present": "true", "pci_component": pci, "last_arrival_at": arrival,
			"presence_snapshot_started_at": stamp(30 * time.Second), "label": "Same graphics adapter",
		}}
	}
	first := device("first-fixture", gpu1, stamp(-time.Hour))
	second := device("second-fixture", gpu2, stamp(-time.Hour))
	stale := device("reinserted-fixture", gpu1, stamp(time.Second))
	ambiguous := device("duplicate-fixture", gpu1, stamp(-time.Hour))
	for _, tt := range []struct {
		name, provider, eventID, class, key, seq string
		rows                                     []evidence.DiagnosticRow
		target                                   string
		status                                   string
		reason                                   evidence.Reason
	}{
		{"single GPU", "Microsoft-Windows-WHEA-Logger", "17", "hardware_error_report", gpu1, "11", []evidence.DiagnosticRow{first}, first.DeviceInstance, evidence.Linked, ""},
		{"same name, different PCI location", "Microsoft-Windows-WHEA-Logger", "17", "hardware_error_report", gpu2, "11", []evidence.DiagnosticRow{first, second}, second.DeviceInstance, evidence.Linked, ""},
		{"missing device", "Microsoft-Windows-WHEA-Logger", "17", "hardware_error_report", gpu2, "11", []evidence.DiagnosticRow{first}, "", evidence.Unresolved, evidence.ObjectAbsent},
		{"arrival after event", "Microsoft-Windows-WHEA-Logger", "17", "hardware_error_report", gpu1, "11", []evidence.DiagnosticRow{stale}, "", evidence.Unresolved, evidence.WindowInsufficient},
		{"duplicate PCI observation", "Microsoft-Windows-WHEA-Logger", "17", "hardware_error_report", gpu1, "11", []evidence.DiagnosticRow{first, ambiguous}, "", evidence.Ambiguous, evidence.Partial},
		{"earlier boot", "Microsoft-Windows-WHEA-Logger", "17", "hardware_error_report", gpu1, "9", []evidence.DiagnosticRow{first}, "", evidence.Unresolved, evidence.WindowInsufficient},
		{"unrelated WHEA", "Microsoft-Windows-WHEA-Logger", "18", "hardware_error_report", gpu1, "11", []evidence.DiagnosticRow{first}, "", evidence.Unresolved, evidence.Unsupported},
		{"TDR driver label only", "Display", "4101", "display_recovery", "", "11", []evidence.DiagnosticRow{first}, "", evidence.Unresolved, evidence.Unsupported},
	} {
		t.Run(tt.name, func(t *testing.T) {
			diagnostics := []evidence.DiagnosticDataset{
				{Provider: "PV10", Check: "hardware.devices", Scope: "devices", Observed: at.Add(time.Minute), Rows: tt.rows},
				{Provider: "PV05-failures", Check: "system.failure_episodes", Scope: "failures", Observed: at.Add(time.Minute), Rows: []evidence.DiagnosticRow{
					{Entity: "System", Values: map[string]string{"kind": "channel_coverage", "malformed_records": "0", "query_complete_for_retained_records": "true"}},
					{Entity: "boot-fixture", Values: map[string]string{"classification": "boot_started", "channel": "System", "provider": "Microsoft-Windows-Kernel-General", "event_id": "12", "record_id": "10", "occurred_at": stamp(-2 * time.Hour)}},
					{Entity: "event-fixture", Values: map[string]string{"classification": tt.class, "channel": "System", "provider": tt.provider, "event_id": tt.eventID, "record_id": tt.seq, "occurred_at": stamp(0), "pci_component": tt.key}},
				}},
			}
			record := scan.Record{ID: "device-fixture", Started: at.Add(time.Second), Completed: at.Add(2 * time.Minute)}
			key := []byte("identity-fixture-key")
			g := normalize(record, key, "boot-fixture", func(p *projection) {
				p.bootStartedNear = at.Add(-2 * time.Hour)
				p.windows(&evidence.WindowsIntelligence{Diagnostics: diagnostics})
			})
			if len(g.Edges) != 1 || g.Edges[0].Status != tt.status || g.Edges[0].Reason != tt.reason || !g.Edges[0].Window.Start.Equal(at) {
				t.Fatalf("attribution = %+v", g.Edges)
			}
			if tt.target != "" && (g.Edges[0].To.ID != PrivateID(key, "device", tt.target) || g.Edges[0].To.Boot != "boot-fixture") {
				t.Fatalf("wrong device: %+v", g.Edges[0])
			}
			results := rootCauses(g)
			if len(results) != 1 || results[0].Status != "ABSTAIN" || !results[0].Window.Start.Equal(at) {
				t.Fatalf("event advanced a causal claim: %+v", results)
			}
		})
	}
}
