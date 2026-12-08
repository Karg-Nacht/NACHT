// SPDX-License-Identifier: GPL-3.0-only

// Package core schedules local providers and arbitrates individual capabilities.
package core

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"os"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"nacht/internal/evidence"
)

type Status string

const (
	Available   Status = "available"
	Partial     Status = "partial"
	Unavailable Status = "unavailable"
	Unsupported Status = "unsupported"
	Restricted  Status = "permission_restricted"
	Disabled    Status = "disabled"
	Stale       Status = "stale"
)

type Capability struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Category    string   `json:"category"`
	Description string   `json:"description"`
	Platforms   []string `json:"platforms"`
	Permissions []string `json:"required_permissions"`
	Unit        string   `json:"unit,omitempty"`
}

type Sample struct {
	Missing    evidence.Reason `json:"-"`
	Capability string          `json:"capability_id"`
	Entity     string          `json:"entity,omitempty"`
	Value      any             `json:"value"`
	Unit       string          `json:"unit"`
	Timestamp  time.Time       `json:"timestamp"`
	Provider   string          `json:"provider_id"`
	Status     Status          `json:"status"`
	Reason     string          `json:"reason,omitempty"`
}

type Assessment struct {
	Capability
	Status       Status     `json:"status"`
	Selected     string     `json:"selected_provider,omitempty"`
	Preferred    string     `json:"preferred_provider,omitempty"`
	Alternatives []string   `json:"alternative_providers"`
	Updated      *time.Time `json:"last_update"`
	Reason       string     `json:"reason,omitempty"`
	Samples      []Sample   `json:"samples"`
}

type Metadata struct {
	ID           string        `json:"id"`
	Name         string        `json:"name"`
	Platforms    []string      `json:"platforms"`
	Capabilities []string      `json:"capabilities"`
	Priority     int           `json:"priority"`
	Timeout      time.Duration `json:"-"`
	Interval     time.Duration `json:"-"`
}

type Observation struct {
	Fields  []evidence.Observation
	Data    any
	Samples []Sample
}

type Provider struct {
	Metadata
	Probe   func(context.Context) error
	Collect func(context.Context) (Observation, error)
}

type Failure struct {
	Status Status
	Err    error
}

func (f Failure) Error() string { return f.Err.Error() }
func (f Failure) Unwrap() error { return f.Err }

type Health struct {
	Metadata
	Timeout             string     `json:"collection_timeout"`
	Interval            string     `json:"collection_interval"`
	Discovery           Status     `json:"discovery_status"`
	Health              Status     `json:"health"`
	LastProbe           *time.Time `json:"last_probe"`
	LastSuccessfulProbe *time.Time `json:"last_successful_probe"`
	LastSuccess         *time.Time `json:"last_successful_collection"`
	LastError           string     `json:"last_error,omitempty"`
	Failures            int        `json:"consecutive_failures"`
	Timeouts            uint64     `json:"timeout_count"`
	Selected            []string   `json:"selected_for"`
	RetryAt             *time.Time `json:"next_attempt"`
}

type observationCheckpointKey struct{}

// PublishObservation records immutable partial data for the current attempt.
func PublishObservation(ctx context.Context, observation Observation) {
	if publish, ok := ctx.Value(observationCheckpointKey{}).(func(Observation)); ok {
		publish(observation)
	}
}

type providerState struct {
	provider    Provider
	checkpoint  Observation
	observation Observation
	err         error
	health      Health
	updated     time.Time
	started     time.Time
	next        time.Time
	done        chan struct{}
	busy        bool
	waiters     int
	stop        context.CancelCauseFunc
	background  func() bool
}

type Registry struct {
	mu          sync.Mutex
	platform    string
	defs        map[string]Capability
	providers   map[string]*providerState
	preferences map[string]string
	chosen      map[string]string
	fallback    bool
	workers     chan struct{}
	admission   chan struct{}
	native      [nativeFamilyCount]*nativeLane
	log         *slog.Logger
}

func New(platform string, preferred map[string]string, fallback bool, logger *slog.Logger) *Registry {
	prefs := make(map[string]string, len(preferred))
	for capability, provider := range preferred {
		prefs[capability] = provider
	}
	r := &Registry{platform: platform, defs: map[string]Capability{}, providers: map[string]*providerState{},
		preferences: prefs, chosen: map[string]string{}, fallback: fallback, workers: make(chan struct{}, 16), log: logger}
	if platform == "windows" {
		r.admission = make(chan struct{}, cap(r.workers)+8)
		for i := range r.native {
			r.native[i] = newNativeLane()
		}
	}
	return r
}

func (r *Registry) RegisterCapability(c Capability) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if c.ID == "" || c.Name == "" || len(c.Platforms) == 0 {
		return errors.New("incomplete capability metadata")
	}
	if _, exists := r.defs[c.ID]; exists {
		return fmt.Errorf("duplicate capability %q", c.ID)
	}
	c.Platforms = slices.Clone(c.Platforms)
	c.Permissions = append([]string{}, c.Permissions...)
	r.defs[c.ID] = c
	return nil
}

func (r *Registry) Register(p Provider) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if p.ID == "" || p.Name == "" || len(p.Platforms) == 0 || p.Timeout <= 0 || p.Interval <= 0 || len(p.Capabilities) == 0 || p.Collect == nil {
		return errors.New("incomplete provider contract")
	}
	if _, exists := r.providers[p.ID]; exists {
		return fmt.Errorf("duplicate provider %q", p.ID)
	}
	seen := map[string]bool{}
	for _, id := range p.Capabilities {
		if _, ok := r.defs[id]; !ok || seen[id] {
			return fmt.Errorf("invalid capability %q for %s", id, p.ID)
		}
		seen[id] = true
	}
	p.Platforms, p.Capabilities = slices.Clone(p.Platforms), slices.Clone(p.Capabilities)
	state := Unavailable
	if !slices.Contains(p.Platforms, r.platform) {
		state = Unsupported
	}
	r.providers[p.ID] = &providerState{provider: p, health: Health{Metadata: p.Metadata, Timeout: p.Timeout.String(),
		Interval: p.Interval.String(), Health: state, Discovery: state, Selected: []string{}}}
	return nil
}

func (r *Registry) ValidatePreference(capability, provider string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	def, ok := r.defs[capability]
	if !ok {
		return fmt.Errorf("unknown capability %q", capability)
	}
	if provider == "" {
		return nil
	}
	p, ok := r.providers[provider]
	if !ok {
		return fmt.Errorf("unknown provider %q", provider)
	}
	if !slices.Contains(p.provider.Capabilities, capability) || !slices.Contains(p.provider.Platforms, r.platform) ||
		!slices.Contains(def.Platforms, r.platform) {
		return fmt.Errorf("%s cannot provide %s on %s", provider, capability, r.platform)
	}
	return nil
}

// Poll starts each due provider once. A waiting caller joins any in-flight observation.
func (r *Registry) Poll(ctx context.Context, ids []string, probe, force, wait bool) {
	if ctx.Err() != nil {
		return
	}
	r.mu.Lock()
	type subscription struct {
		provider *providerState
		done     <-chan struct{}
	}
	var pending []subscription
	if wait {
		pending = make([]subscription, 0, len(ids))
	}
	now := time.Now()
	for _, id := range ids {
		p := r.providers[id]
		if p == nil || !slices.Contains(p.provider.Platforms, r.platform) {
			continue
		}
		due := !now.Add(10 * time.Millisecond).Before(p.next)
		forceDue := force && (r.admission == nil || p.health.Failures < 2 || due)
		if !p.busy && (forceDue || p.health.Discovery != Disabled && due) {
			parent := ctx
			if r.admission != nil {
				select {
				case r.admission <- struct{}{}:
				default:
					p.err = evidence.Budget
					p.health.Health, p.health.LastError = Unavailable, evidence.Budget.Error()
					p.updated, p.next = now, now.Add(p.provider.Interval)
					next := p.next
					p.health.RetryAt = &next
					p.observation, p.checkpoint = Observation{}, Observation{}
					continue
				}
				parent, p.stop = context.WithCancelCause(context.WithoutCancel(ctx))
			}
			p.done = make(chan struct{})
			p.busy = true
			p.checkpoint = Observation{}
			p.started = now
			go r.run(parent, p, probe || p.health.Discovery != Available)
		}
		if p.done == nil {
			continue
		}
		if wait {
			p.waiters++
			pending = append(pending, subscription{p, p.done})
		} else if r.admission != nil && p.background == nil {
			done := p.done
			p.background = context.AfterFunc(ctx, func() {
				r.mu.Lock()
				defer r.mu.Unlock()
				if p.done == done {
					p.background = nil
					r.stopUnobserved(p, ctx.Err())
				}
			})
		}
	}
	r.mu.Unlock()
	defer func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		for _, sub := range pending {
			if sub.provider.done == sub.done {
				sub.provider.waiters--
				r.stopUnobserved(sub.provider, ctx.Err())
			}
		}
	}()
	for _, sub := range pending {
		select {
		case <-sub.done:
		case <-ctx.Done():
			return
		}
	}
}

// The non-waiting monitor retains a live subscription until its context ends.
func (r *Registry) stopUnobserved(p *providerState, reason error) {
	if p.stop != nil && p.waiters == 0 && p.background == nil {
		p.stop(reason)
	}
}

type outcome struct {
	observation    Observation
	err            error
	completedProbe bool
	probeErr       error
}

func (r *Registry) run(parent context.Context, state *providerState, probe bool) {
	p := state.provider
	if r.admission != nil {
		defer func() { <-r.admission }()
	}
	ctx, cancel := context.WithTimeout(parent, p.Timeout)
	defer cancel()
	select {
	case r.workers <- struct{}{}:
	case <-ctx.Done():
		err := context.Cause(ctx)
		if r.admission != nil && errors.Is(err, context.DeadlineExceeded) {
			err = evidence.Budget
		}
		r.finish(state, outcome{err: err}, true)
		return
	}
	if r.admission != nil && ctx.Err() != nil {
		<-r.workers
		r.finish(state, outcome{err: context.Cause(ctx)}, true)
		return
	}
	r.mu.Lock()
	attempt := state.done
	r.mu.Unlock()
	ctx = context.WithValue(ctx, observationCheckpointKey{}, func(o Observation) {
		r.mu.Lock()
		defer r.mu.Unlock()
		if ctx.Err() == nil && state.done == attempt {
			state.checkpoint = o
		}
	})
	completed := make(chan outcome, 1)
	go func() {
		result := outcome{completedProbe: probe}
		defer func() {
			if r.admission != nil && recover() != nil {
				result = outcome{err: evidence.Transient}
			}
			<-r.workers
			completed <- result
		}()
		if probe && p.Probe != nil {
			result.probeErr = p.Probe(ctx)
		}
		if result.probeErr != nil {
			result.err = result.probeErr
		} else if r.admission != nil && ctx.Err() != nil {
			result.err = context.Cause(ctx)
		} else {
			result.observation, result.err = p.Collect(ctx)
		}
	}()
	select {
	case result := <-completed:
		if ctx.Err() != nil {
			result = outcome{err: context.Cause(ctx)}
		}
		r.finish(state, result, true)
	case <-ctx.Done():
		r.finish(state, outcome{err: context.Cause(ctx)}, false)
		// A non-cooperative native call keeps its slot until it returns.
		<-completed
		r.mu.Lock()
		state.busy = false
		r.mu.Unlock()
	}
}

func (r *Registry) finish(p *providerState, result outcome, done bool) {
	now := time.Now()
	r.mu.Lock()
	previousError := p.health.LastError
	if result.err != nil && result.observation.Data == nil && len(result.observation.Samples) == 0 && len(result.observation.Fields) == 0 {
		result.observation = p.checkpoint
	}
	p.checkpoint = Observation{}
	p.observation = result.observation
	p.err, p.updated = result.err, now
	if result.completedProbe {
		p.health.LastProbe = &now
		p.health.Discovery = stateOf(result.probeErr)
		if result.probeErr == nil {
			p.health.LastSuccessfulProbe = &now
		}
	}
	usable := 0
	for i := range p.observation.Samples {
		s := &p.observation.Samples[i]
		if !slices.Contains(p.provider.Capabilities, s.Capability) {
			s.Capability, s.Value = "", nil
			continue
		}
		s.Provider = p.provider.ID
		if s.Timestamp.IsZero() {
			s.Timestamp = now
		}
		if s.Unit == "" {
			s.Unit = r.defs[s.Capability].Unit
		}
		if s.Status == "" {
			s.Status = Unavailable
		}
		if value, ok := s.Value.(float64); ok && (math.IsNaN(value) || math.IsInf(value, 0)) {
			s.Value, s.Status, s.Reason = nil, Unavailable, "measurement is not finite"
			s.Missing = evidence.Malformed
		}
		if s.Status == Available || s.Status == Partial {
			if s.Value != nil {
				usable++
			} else {
				s.Status = Unavailable
				s.Missing = evidence.Malformed
			}
		} else {
			s.Value = nil
		}
	}
	p.health.Health = stateOf(result.err)
	p.health.LastError = ""
	if usable > 0 {
		p.health.LastSuccess = &now
	}
	interval := p.provider.Interval
	if result.err != nil || usable == 0 {
		p.health.Failures++
		if errors.Is(result.err, context.DeadlineExceeded) {
			p.health.Timeouts++
		}
		if result.err != nil {
			p.health.LastError = result.err.Error()
		}
		if usable == 0 && result.err == nil {
			p.health.Health, p.health.LastError = Unavailable, "provider produced no usable readings"
		}
		if usable > 0 {
			p.health.Health = Partial
			p.health.Failures = 0
		} else {
			interval = max(interval, min(time.Minute, 2*time.Second<<min(5, p.health.Failures-1)))
		}
	} else {
		p.health.Failures = 0
	}
	p.next = p.started.Add(interval)
	if p.health.Failures > 0 {
		p.next = now.Add(interval)
	}
	// Point to a copy because next changes after each refresh.
	next := p.next
	p.health.RetryAt = &next
	if p.background != nil {
		p.background()
		p.background = nil
	}
	if p.stop != nil {
		p.stop(nil)
		p.stop = nil
	}
	p.waiters = 0
	close(p.done)
	p.done = nil
	p.busy = !done
	id, currentError := p.provider.ID, p.health.LastError
	r.mu.Unlock()
	if r.log != nil && currentError != "" && currentError != previousError {
		r.log.Debug("collector returned an issue", "provider", id, "error", currentError)
	}
}

func stateOf(err error) Status {
	if err == nil {
		return Available
	}
	var failure Failure
	if errors.As(err, &failure) {
		return failure.Status
	}
	if errors.Is(err, os.ErrPermission) {
		return Restricted
	}
	return Unavailable
}

func (r *Registry) Data(id string) (any, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.providers[id]
	if p == nil {
		return nil, errors.New("collector is not registered")
	}
	if stale(p, time.Now()) {
		return nil, errors.New("last collection is stale")
	}
	return p.observation.Data, p.err
}

// DataSince exposes a completed or checkpointed attempt in the requested epoch.
func (r *Registry) DataSince(id string, earliest time.Time) (any, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.providers[id]
	if p == nil || p.started.Before(earliest) {
		return nil, evidence.Stale
	}
	if p.done != nil {
		return p.checkpoint.Data, evidence.Partial
	}
	return p.observation.Data, p.err
}

func stale(p *providerState, now time.Time) bool {
	return !p.updated.IsZero() && now.Sub(p.updated) > max(5*time.Second, 3*p.provider.Interval+p.provider.Timeout)
}

func (r *Registry) Capabilities() []Assessment {
	r.mu.Lock()
	var switches [][3]string
	result := make([]Assessment, 0, len(r.defs))
	for id, def := range r.defs {
		a := r.assess(def, time.Now())
		if previous := r.chosen[id]; previous != a.Selected {
			if previous != "" || a.Preferred != "" {
				switches = append(switches, [3]string{id, previous, a.Selected})
			}
			r.chosen[id] = a.Selected
		}
		result = append(result, a)
	}
	r.mu.Unlock()
	if r.log != nil {
		for _, event := range switches {
			r.log.Info("capability provider changed", "capability", event[0], "previous", event[1], "provider", event[2])
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}

// AllowsProvider applies capability preference policy before a scoped poll.
func (r *Registry) AllowsProvider(capability, provider string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.permittedByPreference(capability, provider)
}

func (r *Registry) permittedByPreference(capability, provider string) bool {
	preferred := r.preferences[capability]
	return preferred == "" || preferred == provider || r.fallback
}

func (r *Registry) assess(def Capability, now time.Time) Assessment {
	a := Assessment{Capability: def, Status: Unavailable, Preferred: r.preferences[def.ID], Alternatives: []string{}, Samples: []Sample{}}
	a.Platforms = slices.Clone(def.Platforms)
	a.Permissions = append([]string{}, def.Permissions...)
	if !slices.Contains(def.Platforms, r.platform) {
		a.Status, a.Reason = Unsupported, "capability is not implemented on this platform"
		return a
	}
	var candidates []*providerState
	for _, p := range r.providers {
		if slices.Contains(p.provider.Capabilities, def.ID) && slices.Contains(p.provider.Platforms, r.platform) {
			candidates = append(candidates, p)
		}
	}
	previous := r.chosen[def.ID]
	sort.Slice(candidates, func(i, j int) bool {
		x, y := candidates[i].provider, candidates[j].provider
		if x.ID == a.Preferred || y.ID == a.Preferred {
			return x.ID == a.Preferred
		}
		if x.Priority != y.Priority {
			return x.Priority > y.Priority
		}
		if x.ID == previous || y.ID == previous {
			return x.ID == previous
		}
		return x.ID < y.ID
	})
	bestStatus, bestReason := Unavailable, "no compatible provider is configured"
	if len(candidates) > 0 {
		bestReason = "provider has not reported yet"
	}
	var preferredReason string
	if a.Preferred != "" {
		preferredReason = "preferred provider is not configured or compatible"
	}
	haveCandidate := false
	for _, p := range candidates {
		samples, status, reason := readings(p, def.ID, now)
		if p.provider.ID == a.Preferred {
			preferredReason = ""
			if status != Available && status != Partial {
				preferredReason = "preferred provider " + a.Preferred + ": " + reason
			}
		}
		if !r.permittedByPreference(def.ID, p.provider.ID) {
			continue
		}
		if !haveCandidate {
			bestStatus, bestReason, haveCandidate = status, reason, true
			if !p.updated.IsZero() {
				at := p.updated
				a.Updated = &at
			}
			a.Samples = samples
		}
		selectable := status == Available || status == Partial
		better := a.Selected != a.Preferred && a.Status == Partial && status == Available
		if selectable && (a.Selected == "" || better) {
			a.Selected, a.Status, a.Samples, a.Reason = p.provider.ID, status, samples, reason
			at := p.updated
			a.Updated = &at
		}
	}
	for _, p := range candidates {
		if p.provider.ID != a.Selected {
			a.Alternatives = append(a.Alternatives, p.provider.ID)
		}
	}
	if a.Selected == "" {
		a.Status, a.Reason = bestStatus, bestReason
		if len(a.Samples) == 0 {
			if a.Updated != nil {
				now = *a.Updated
			}
			a.Samples = []Sample{{Capability: def.ID, Unit: def.Unit, Timestamp: now, Status: a.Status, Reason: a.Reason}}
		}
	}
	if preferredReason != "" {
		if a.Selected == "" {
			a.Reason = preferredReason
		} else {
			a.Reason = strings.Trim(strings.Join([]string{preferredReason, a.Reason}, "; "), "; ")
		}
	}
	return a
}

func readings(p *providerState, id string, now time.Time) ([]Sample, Status, string) {
	samples := []Sample{}
	available, partial := 0, 0
	status, reason := stateOf(p.err), p.health.LastError
	if p.updated.IsZero() {
		return samples, Unavailable, "provider has not reported yet"
	}
	for _, s := range p.observation.Samples {
		if s.Capability != id {
			continue
		}
		if stale(p, now) {
			s.Status, s.Value, s.Reason = Stale, nil, "last collection is stale"
		}
		switch s.Status {
		case Available:
			available++
		case Partial:
			partial++
		default:
			status = s.Status
		}
		if s.Reason != "" {
			reason = s.Reason
		}
		samples = append(samples, s)
	}
	switch {
	case available == len(samples) && available > 0:
		return samples, Available, ""
	case available+partial > 0:
		if reason == "" {
			reason = "some readings are unavailable"
		}
		return samples, Partial, reason
	}
	if stale(p, now) {
		return samples, Stale, "last collection is stale"
	}
	if status == Available {
		status = Unavailable
	}
	if reason == "" {
		reason = "no usable reading for this capability"
	}
	return samples, status, reason
}

func (r *Registry) Providers() []Health {
	capabilities := r.Capabilities()
	r.mu.Lock()
	defer r.mu.Unlock()
	values := make([]Health, 0, len(r.providers))
	for id, p := range r.providers {
		h := p.health
		h.Capabilities, h.Platforms = slices.Clone(h.Capabilities), slices.Clone(h.Platforms)
		h.Platforms, h.Capabilities = slices.Clone(h.Platforms), slices.Clone(h.Capabilities)
		for _, c := range capabilities {
			if c.Selected == id {
				h.Selected = append(h.Selected, c.ID)
			}
		}
		values = append(values, h)
	}
	sort.Slice(values, func(i, j int) bool { return values[i].ID < values[j].ID })
	return values
}
