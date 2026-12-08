// SPDX-License-Identifier: GPL-3.0-only

package intelligence

import (
	"cmp"
	"fmt"
	"slices"
	"time"

	"nacht/internal/evidence"
)

const rootVersion = 1

type episodeSpec struct {
	title, explanation, missing, next string
	alternatives                      []string
}

var episodeKinds = map[string]episodeSpec{
	"unattributed_restart": {"Unexpected restart was recorded", "Kernel-Power event 41 records that Windows did not shut down cleanly.",
		"Independent evidence of what happened before the restart", "Inspect nearby BugCheck, WHEA, and power records in Event Viewer.",
		[]string{"Power interruption", "Thermal or power protection", "Hardware fault", "Operating system or driver failure", "Unknown cause"}},
	"hardware_error_report": {"Windows reported a hardware error", "WHEA records a hardware error report. Device attribution requires a verified link.",
		"Exact device and boot attribution", "Inspect the WHEA error record and compare the reported PCI location with current device topology.",
		[]string{"Corrected hardware error", "Device, bus or firmware fault", "Unknown affected device"}},
	"display_recovery": {"Windows recorded a display recovery", "The display recovery event identifies the observation class.",
		"Exact adapter and boot attribution", "Inspect the display and WHEA events and the DXGI adapter identities.",
		[]string{"Display driver timeout", "GPU or bus fault", "Unknown adapter"}},
	"application_failure": {"Windows recorded an application failure", "The event records an application failure.",
		"Exact process instance and failure context", "Inspect the Application Error and Windows Error Reporting records.",
		[]string{"Application fault", "Dependency or driver fault", "Unknown failure context"}},
	"reported_application_failure": {"Windows Error Reporting recorded a failure", "The event records a submitted or queued failure report.",
		"Exact process instance and report-to-crash association", "Compare the WER record with the Application Error event and its process identity.",
		[]string{"Application fault", "Dependency or driver fault", "Unknown failure context"}},
}

func rank(status string) int {
	if status == "CANDIDATE" {
		return 1
	}
	return 0
}

func rootCauses(g Graph) []Result {
	events := map[string]Observation{}
	bugchecks := map[string][]Observation{}
	for _, o := range g.Observations {
		if !usable(o) || o.Entity.Kind != "event" || o.Entity.Quality != "exact" {
			continue
		}
		switch o.Field {
		case "event.classification":
			if _, ok := episodeKinds[o.Value.Text]; !ok {
				continue
			}
			// A repeated Event Log query supplies the same event, even when
			// its query window or collection timestamp differs.
			if prior, ok := events[o.Entity.ID]; !ok || o.Collected.After(prior.Collected) {
				events[o.Entity.ID] = o
			}
		case "event.bugcheck_code":
			if o.Value.Unsigned != nil {
				bugchecks[o.Entity.ID] = append(bugchecks[o.Entity.ID], o)
			}
		}
	}
	type attributed struct {
		fact    Observation
		related Entity
	}
	attributions := map[string]Entity{}
	conflictingLinks := map[string]bool{}
	for _, edge := range g.Edges {
		if edge.Kind != "event_affected_entity" || edge.Status != evidence.Linked || edge.From.Kind != "event" ||
			edge.To.Quality != "exact" || edge.To.Boot == "" {
			continue
		}
		fact, ok := events[edge.From.ID]
		if !ok || fact.Entity != edge.From || edge.From.Boot != edge.To.Boot || !edge.Window.contains(fact.At) {
			continue
		}
		if !(fact.Value.Text == "hardware_error_report" && (edge.To.Kind == "device" || edge.To.Kind == "adapter") ||
			fact.Value.Text == "display_recovery" && edge.To.Kind == "adapter") {
			continue
		}
		if prior := attributions[edge.From.ID]; prior.ID != "" && prior != edge.To {
			conflictingLinks[edge.From.ID] = true
		}
		attributions[edge.From.ID] = edge.To
	}
	var order []attributed
	for _, fact := range events {
		target := attributions[fact.Entity.ID]
		if conflictingLinks[fact.Entity.ID] {
			target = Entity{}
		}
		order = append(order, attributed{fact, target})
	}
	slices.SortFunc(order, func(a, b attributed) int {
		return cmp.Or(a.fact.At.Compare(b.fact.At), cmp.Compare(a.fact.ID, b.fact.ID))
	})

	latestHardware := map[string]Observation{}
	out := []Result{}
	for _, event := range order {
		o, target := event.fact, event.related
		category := o.Value.Text
		spec := episodeKinds[category]
		entity := o.Entity
		if target.ID != "" {
			entity = target
		}
		r := newResult(g, entity, "root-cause-v1", "root_cause", spec.title, rootVersion, o.Entity.ID)
		r.Window = Window{o.At, o.At}
		r.Status, r.Summary, r.Explanation, r.Next, r.Alternatives = "ABSTAIN", "Cause unresolved", spec.explanation, spec.next, spec.alternatives
		r.Confidence, r.Witnesses = assess([]Observation{o}, nil, []string{spec.missing})
		if conflictingLinks[o.Entity.ID] {
			r.Confidence.Reasons = append(r.Confidence.Reasons, "Verified attribution records disagree about the affected entity.")
		}
		switch category {
		case "unattributed_restart":
			var support, counter []Observation
			var code uint64
			for _, w := range bugchecks[o.Entity.ID] {
				if !w.At.Equal(o.At) || w.Scope != o.Scope {
					continue
				}
				n := *w.Value.Unsigned
				if n > 0 && code == 0 {
					code = n
				}
				if n == 0 {
					counter = append(counter, w)
				} else {
					support = append(support, w)
				}
			}
			if code != 0 {
				var consistent []Observation
				for _, w := range support {
					if *w.Value.Unsigned != code {
						counter = append(counter, w)
					} else {
						consistent = append(consistent, w)
					}
				}
				r.Confidence, r.Witnesses = assess(append([]Observation{o}, consistent...), counter, nil)
				if len(counter) == 0 {
					r.Status, r.Summary = "CANDIDATE", "Windows recorded bugcheck metadata"
					r.Explanation = fmt.Sprintf("The same event reported bugcheck code 0x%X. The code associates an operating-system crash with this restart. The underlying trigger remains unresolved.", code)
					r.Alternatives = []string{"Driver failure", "Operating system failure", "Hardware-triggered bugcheck", "Unknown bugcheck trigger"}
					r.Witnesses.Missing = append(r.Witnesses.Missing, "Bugcheck details and independent triggering evidence")
				} else {
					r.Explanation = "The record projections disagree about the bugcheck code."
				}
			}
		case "hardware_error_report":
			if target.ID != "" {
				latestHardware[target.key()] = o
				r.Summary = "WHEA reporting component identified"
				r.Explanation = "The event and current PCI topology identify the reporting component within the same boot. The failure mechanism remains unresolved."
				r.Confidence, r.Witnesses = assess([]Observation{o}, nil, []string{"Independent evidence of what caused the hardware error"})
			}
		case "display_recovery":
			if previous, ok := latestHardware[target.key()]; ok && target.Kind == "adapter" && target.ID != "" && previous.At.Before(o.At) && o.At.Sub(previous.At) <= 2*time.Minute {
				r.Status, r.Summary = "CANDIDATE", "Hardware error preceded display recovery on the same adapter"
				r.Explanation = "Verified adapter and boot identities link both records. The sequence supports examining the device, bus and driver."
				r.Window.Start = previous.At
				r.Confidence, r.Witnesses = assess([]Observation{o, previous}, nil, nil)
				r.Witnesses.Missing = append(r.Witnesses.Missing, "Independent confirmation of the failure mechanism")
			}
		}
		out = append(out, r)
	}
	slices.SortFunc(out, func(a, b Result) int {
		return cmp.Or(cmp.Compare(rank(b.Status), rank(a.Status)), b.Window.End.Compare(a.Window.End), cmp.Compare(a.ID, b.ID))
	})
	return out[:min(len(out), 64)]
}
