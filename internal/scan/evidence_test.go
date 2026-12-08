// SPDX-License-Identifier: GPL-3.0-only

package scan

import (
	"encoding/json"
	"strings"
	"testing"

	"nacht/internal/evidence"
)

func TestEvidenceManifestRetainsMissingAndConflictingSlots(t *testing.T) {
	reasons := []evidence.Reason{evidence.Restricted, evidence.SourceAbsent, evidence.ObjectAbsent,
		evidence.NotApplicable, evidence.Unsupported, evidence.Disabled, evidence.Stale, evidence.Partial,
		evidence.Timeout, evidence.Transient, evidence.Malformed, evidence.Unknown}
	check := Check{ID: "test", Category: "fixture"}
	result := Result{CheckID: check.ID, Status: Info}
	field := func(id string) evidence.Field { return evidence.Field{ID: id, Scope: "fixture"} }
	for _, reason := range reasons {
		f := field(string(reason))
		check.Fields = append(check.Fields, f)
		state := evidence.Missing
		if reason == evidence.Stale {
			state = evidence.Outdated
		}
		if reason == evidence.Partial {
			state = evidence.Incomplete
		}
		result.Observations = append(result.Observations, evidence.Observation{Field: f, Reason: reason, State: state})
	}
	zero, one := int64(0), int64(1)
	check.Fields = append(check.Fields, field("empty"), field("conflict"), field("unpublished"))
	result.Observations = append(result.Observations,
		evidence.Observation{Field: field("empty"), Provider: "fixture", Value: &zero, State: evidence.Observed},
		evidence.Observation{Field: field("conflict"), Provider: "first", Value: &zero, State: evidence.Observed},
		evidence.Observation{Field: field("conflict"), Provider: "second", Value: &one, State: evidence.Observed})
	s := summarizeEvidence(expectedScope(Custom, []Check{check}), []Result{result})
	c := s.Coverage.Fields
	if c.Expected != 15 || c.Observed != 1 || c.ApplicabilityUnknown != 2 || c.NotApplicable != 1 ||
		c.Applicable != 12 || c.Reasons[evidence.Partial] != 2 || c.Reasons[evidence.Restricted] != 1 ||
		c.Lower == nil || *c.Lower != 1.0/14 || c.Upper == nil || *c.Upper != 1.0/12 {
		t.Fatalf("field coverage: %+v", c)
	}
	for i, reason := range reasons {
		o := s.Observations[i+1]
		raw, err := json.Marshal(o)
		if o.Reason != reason || err != nil || !strings.Contains(string(raw), `"value":null`) {
			t.Fatalf("fixture %s: %s (%v)", reason, raw, err)
		}
	}
	raw, _ := json.Marshal(s.Observations[len(reasons)+1])
	if !strings.Contains(string(raw), `"value":0`) {
		t.Fatalf("valid empty enumeration was lost: %s", raw)
	}
}
