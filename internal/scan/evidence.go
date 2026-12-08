// SPDX-License-Identifier: GPL-3.0-only

package scan

import (
	"fmt"

	"nacht/internal/evidence"
)

const executionField = "check.execution"

func expectedScope(profile Profile, checks []Check) *evidence.Manifest {
	manifest := &evidence.Manifest{Version: 1, Profile: string(profile), Fields: []evidence.Field{}}
	for _, c := range checks {
		manifest.Fields = append(manifest.Fields, evidence.Field{CheckID: c.ID, ID: executionField, Scope: c.Category})
		for _, field := range c.Fields {
			field.CheckID = c.ID
			manifest.Fields = append(manifest.Fields, field)
		}
	}
	return manifest
}

func summarizeEvidence(manifest *evidence.Manifest, checks []Result) *evidence.Snapshot {
	s := evidence.Empty("")
	s.State, s.Manifest = "complete", manifest
	results := make(map[string]Result, len(checks))
	type fieldKey struct{ check, id, scope string }
	published := map[fieldKey]evidence.Observation{}
	for _, c := range checks {
		results[c.CheckID] = c
		s.Attempts = append(s.Attempts, c.Attempts...)
		mergeWindowsEvidence(&s, c.Intelligence)
		for _, observation := range c.Observations {
			k := fieldKey{c.CheckID, observation.Field.ID, observation.Scope}
			if previous, ok := published[k]; ok {
				// Ambiguous candidates cannot establish the slot's value.
				if observation.State == evidence.Observed && previous.State == evidence.Observed {
					if previous.Value == nil || observation.Value == nil || *previous.Value != *observation.Value {
						observation = evidence.Observation{Field: observation.Field, State: evidence.Incomplete, Reason: evidence.Partial}
					}
				} else if previous.State == evidence.Observed || previous.Provider == "" && previous.State == evidence.Incomplete {
					continue
				}
			}
			published[k] = observation
		}
	}
	var execution, fields []evidence.Observation
	for _, field := range manifest.Fields {
		result := results[field.CheckID]
		o, found := published[fieldKey{field.CheckID, field.ID, field.Scope}]
		if !found {
			o = evidence.Observation{State: evidence.Missing, Reason: evidence.Unknown}
			if result.Missing.Valid() {
				o.Reason, o.Native = result.Missing, result.Native
			}
			if field.ID == executionField {
				if result.Missing == "" && (result.Status == Pass || result.Status == Info || result.Status == Warning) {
					o.State, o.Reason = evidence.Observed, ""
				}
				if result.Status == Timeout {
					o.Reason = evidence.Timeout
				}
				if o.Reason == evidence.Partial {
					o.State = evidence.Incomplete
				}
				o.SetTime(result.Completed)
			}
		}
		o.Field = field
		o.ID = fmt.Sprintf("obs-%d", len(s.Observations)+1)
		s.Observations = append(s.Observations, o)
		if field.ID == executionField {
			execution = append(execution, o)
		} else {
			fields = append(fields, o)
		}
	}
	s.Coverage = &evidence.Coverage{Checks: evidence.Count(execution), Fields: evidence.Count(fields)}
	if s.Windows != nil && s.Windows.Events != nil {
		s.Windows.Relationships = evidence.LinkEvents(s.Windows.Events.Records, s.Windows.Processes)
	}
	return &s
}

func mergeWindowsEvidence(snapshot *evidence.Snapshot, in *evidence.WindowsIntelligence) {
	if in == nil {
		return
	}
	if snapshot.Windows == nil {
		snapshot.Windows = &evidence.WindowsIntelligence{Version: evidence.WindowsIntelligenceVersion}
	}
	snapshot.Windows.Diagnostics = append(snapshot.Windows.Diagnostics, in.Diagnostics...)
	if in.Events != nil {
		snapshot.Windows.Events = in.Events
	}
	if in.Processes != nil && (snapshot.Windows.Processes == nil || in.Processes.End.After(snapshot.Windows.Processes.End)) {
		snapshot.Windows.Processes = in.Processes
	}
	if in.Network != nil {
		snapshot.Windows.Network = in.Network
	}
}
