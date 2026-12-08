// SPDX-License-Identifier: GPL-3.0-only

package core

import (
	"errors"
	"slices"
	"time"

	"nacht/internal/evidence"
)

func MissingReason(status Status, err error) evidence.Reason {
	if reason := evidence.FromError(err); reason != "" && reason != evidence.Unknown {
		return reason
	}
	var failure Failure
	if errors.As(err, &failure) {
		status = failure.Status
	}
	switch status {
	case Restricted:
		return evidence.Restricted
	case Disabled:
		return evidence.Disabled
	case Unsupported:
		return evidence.Unsupported
	case Stale:
		return evidence.Stale
	case Partial:
		return evidence.Partial
	default:
		return evidence.Unknown
	}
}

func (r *Registry) CapabilityIDs() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	ids := make([]string, 0, len(r.defs))
	for id := range r.defs {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

// EvidenceForDiscovery projects the already collected arbitration result. It
// exposes a count of usable readings, never a provider's raw sample payload.
func (r *Registry) EvidenceForDiscovery() ([]evidence.Observation, []evidence.Attempt) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	fields := make([]evidence.Observation, 0, len(r.defs))
	attempts := make([]evidence.Attempt, 0, len(r.providers))
	for id, def := range r.defs {
		a := r.assess(def, now)
		o := evidence.Observation{Field: evidence.Field{ID: id, Scope: "registry"}, Provider: a.Selected}
		p := r.providers[a.Selected]
		if p == nil {
			for _, id := range a.Alternatives {
				if a.Preferred == "" || r.fallback || id == a.Preferred {
					p = r.providers[id]
					o.Provider = id
					break
				}
			}
		}
		var err error
		if p != nil {
			err = p.err
			o.Native = evidence.Code(err, "win32")
			o.SetTime(p.updated)
		}
		switch a.Status {
		case Available, Partial:
			count := int64(0)
			for _, s := range a.Samples {
				if s.Value != nil {
					count++
				}
			}
			o.State, o.Value = evidence.Observed, &count
			if a.Status == Partial || err != nil {
				o.State, o.Reason = evidence.Incomplete, MissingReason(Partial, err)
			}
		case Stale:
			o.State, o.Reason = evidence.Outdated, evidence.Stale
		default:
			o.State, o.Reason = evidence.Missing, MissingReason(a.Status, err)
			for _, s := range a.Samples {
				if s.Missing.Valid() {
					o.Reason = s.Missing
					break
				}
			}
		}
		fields = append(fields, o)
	}
	for id, p := range r.providers {
		if p.updated.IsZero() && !p.busy {
			continue
		}
		for _, field := range p.observation.Fields {
			if stale(p, now) {
				field.State, field.Reason, field.Value = evidence.Outdated, evidence.Stale, nil
			}
			fields = append(fields, field)
		}
		a := evidence.Attempt{Provider: id, Running: p.busy, Native: evidence.Code(p.err, "win32")}
		if !p.updated.IsZero() {
			at := p.updated.UTC()
			a.At = &at
			if p.health.Health != Available {
				a.Reason = MissingReason(p.health.Health, p.err)
			}
		}
		attempts = append(attempts, a)
	}
	slices.SortFunc(attempts, func(a, b evidence.Attempt) int {
		if a.Provider < b.Provider {
			return -1
		}
		if a.Provider > b.Provider {
			return 1
		}
		return 0
	})
	return fields, attempts
}
