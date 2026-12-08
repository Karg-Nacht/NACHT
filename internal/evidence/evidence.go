// SPDX-License-Identifier: GPL-3.0-only

// Package evidence describes the scope and outcomes of a diagnostic observation.
package evidence

import (
	"context"
	"errors"
	"os"
	"slices"
	"syscall"
	"time"
)

const Schema = "nacht.evidence.v1"

type Reason string

const (
	Restricted         Reason = "permission_restricted"
	SourceAbsent       Reason = "source_absent"
	ObjectAbsent       Reason = "object_absent"
	NotApplicable      Reason = "not_applicable"
	Unsupported        Reason = "unsupported"
	Disabled           Reason = "disabled"
	Stale              Reason = "stale"
	Partial            Reason = "partial"
	Timeout            Reason = "timeout"
	Transient          Reason = "transient_failure"
	Malformed          Reason = "malformed_response"
	Unknown            Reason = "unknown"
	Canceled           Reason = "canceled"
	Budget             Reason = "budget_exhausted"
	WindowInsufficient Reason = "window_insufficient"
)

func (r Reason) Valid() bool {
	switch r {
	case Restricted, SourceAbsent, ObjectAbsent, NotApplicable, Unsupported, Disabled, Stale,
		Partial, Timeout, Transient, Malformed, Unknown, Canceled, Budget, WindowInsufficient:
		return true
	}
	return false
}

func (r Reason) Error() string { return string(r) }

func FromError(err error) Reason {
	if err == nil {
		return ""
	}
	var typed Reason
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return Timeout
	case errors.Is(err, context.Canceled):
		return Canceled
	case errors.Is(err, os.ErrPermission):
		return Restricted
	case errors.As(err, &typed) && typed.Valid():
		return typed
	default:
		return Unknown
	}
}

type NativeCode struct {
	Domain string `json:"domain"`
	Code   uint32 `json:"code"`
}

func Code(err error, domain string) *NativeCode {
	var code syscall.Errno
	if errors.As(err, &code) {
		return &NativeCode{domain, uint32(code)}
	}
	return nil
}

type State string

const (
	Observed   State = "observed"
	Missing    State = "missing"
	Incomplete State = "partial"
	Outdated   State = "stale"
)

type Field struct {
	CheckID string `json:"check_id"`
	ID      string `json:"field_id"`
	Scope   string `json:"scope"`
}

type Observation struct {
	ID string `json:"id"`
	Field
	Provider string      `json:"provider_id,omitempty"`
	Entity   string      `json:"entity_id,omitempty"`
	At       *time.Time  `json:"observed_at"`
	State    State       `json:"state"`
	Reason   Reason      `json:"reason,omitempty"`
	Native   *NativeCode `json:"native_code,omitempty"`
	Value    *int64      `json:"value"`
}

func (o *Observation) SetTime(at time.Time) {
	if !at.IsZero() {
		utc := at.UTC()
		o.At = &utc
	}
}

// Counts retain eligibility uncertainty and keep failed slots in the denominator.
type Counts struct {
	Expected             int            `json:"expected"`
	Applicable           int            `json:"applicable"`
	ApplicabilityUnknown int            `json:"applicability_unknown"`
	NotApplicable        int            `json:"not_applicable"`
	Observed             int            `json:"observed"`
	Reasons              map[Reason]int `json:"missing_by_reason"`
	Providers            []string       `json:"contributing_providers"`
	Lower                *float64       `json:"lower"`
	Upper                *float64       `json:"upper"`
}

func Count(items []Observation) Counts {
	c := Counts{Expected: len(items), Reasons: map[Reason]int{}, Providers: []string{}}
	for _, o := range items {
		switch {
		case o.State == Observed:
			c.Applicable++
			c.Observed++
		case o.Reason == NotApplicable:
			c.NotApplicable++
		case o.Reason == Unknown:
			c.ApplicabilityUnknown++
		default:
			c.Applicable++
		}
		if o.State != Observed {
			c.Reasons[o.Reason]++
		}
		if (o.State == Observed || o.State == Incomplete) && o.Provider != "" && !slices.Contains(c.Providers, o.Provider) {
			c.Providers = append(c.Providers, o.Provider)
		}
	}
	slices.Sort(c.Providers)
	if n := c.Applicable + c.ApplicabilityUnknown; n != 0 {
		lower := float64(c.Observed) / float64(n)
		c.Lower = &lower
	}
	if c.Applicable != 0 {
		upper := float64(c.Observed) / float64(c.Applicable)
		c.Upper = &upper
	}
	return c
}

type Coverage struct {
	Checks Counts `json:"check_execution"`
	Fields Counts `json:"registered_fields"`
}

type Manifest struct {
	Version int     `json:"version"`
	Profile string  `json:"profile"`
	Fields  []Field `json:"fields"`
}

type Attempt struct {
	Provider string      `json:"provider_id"`
	At       *time.Time  `json:"finished_at"`
	Reason   Reason      `json:"reason,omitempty"`
	Native   *NativeCode `json:"native_code,omitempty"`
	Running  bool        `json:"running"`
}

type Snapshot struct {
	Windows      *WindowsIntelligence `json:"windows_intelligence,omitempty"`
	State        string               `json:"evidence_state"`
	Issue        Reason               `json:"evidence_issue,omitempty"`
	Manifest     *Manifest            `json:"manifest"`
	Entities     []struct{}           `json:"entities"`
	Attempts     []Attempt            `json:"attempts"`
	Observations []Observation        `json:"observations"`
	Coverage     *Coverage            `json:"coverage"`
	Explanations []struct{}           `json:"explanations"`
}

func Empty(reason Reason) Snapshot {
	return Snapshot{State: "unavailable", Issue: reason, Entities: []struct{}{}, Attempts: []Attempt{},
		Observations: []Observation{}, Explanations: []struct{}{}}
}
