// SPDX-License-Identifier: GPL-3.0-only

// Package scan runs registered read-only checks and retains partial evidence.
package scan

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"nacht/internal/evidence"
)

type Profile string

const (
	Quick       Profile = "quick"
	Full        Profile = "full"
	Security    Profile = "security"
	Performance Profile = "performance"
	Network     Profile = "network"
	Startup     Profile = "startup"
	Custom      Profile = "custom"
)

func Profiles() []Profile {
	return []Profile{Quick, Full, Security, Performance, Network, Startup, Custom}
}

type Status string

const (
	Pass        Status = "PASS"
	Info        Status = "INFO"
	Warning     Status = "WARNING"
	Error       Status = "ERROR"
	Unavailable Status = "UNAVAILABLE"
	Skipped     Status = "SKIPPED"
	Timeout     Status = "TIMEOUT"
)

type Check struct {
	ID           string                              `json:"id"`
	Name         string                              `json:"name"`
	Description  string                              `json:"description"`
	Category     string                              `json:"category"`
	Profiles     []Profile                           `json:"profiles"`
	ExtendedOnly bool                                `json:"-"`
	Fields       []evidence.Field                    `json:"-"`
	Capabilities []string                            `json:"capabilities,omitempty"`
	Platform     string                              `json:"platform,omitempty"`
	Timeout      time.Duration                       `json:"-"`
	Cost         string                              `json:"cost"`
	ReadOnly     bool                                `json:"read_only"`
	Run          func(context.Context, Input) Result `json:"-"`
}

type progressCollectorKey struct{}

// Publish retains an immutable checkpoint if the collector is still running at
// cutoff. The collector must give ownership of the supplied result to the scan.
func Publish(ctx context.Context, result Result) {
	if collect, ok := ctx.Value(progressCollectorKey{}).(func(Result)); ok {
		collect(result)
	}
}

type Input struct {
	Duration    time.Duration
	Extended    bool
	Analysis    bool
	EventWindow string
}

type Evidence struct {
	Source     string    `json:"source"`
	Object     string    `json:"object,omitempty"`
	Value      string    `json:"value"`
	ObservedAt time.Time `json:"observed_at"`
	Sensitive  bool      `json:"sensitive,omitempty"`
}

type Finding struct {
	ID             string     `json:"id"`
	RuleID         string     `json:"rule_id"`
	Fingerprint    string     `json:"fingerprint"`
	Category       string     `json:"category"`
	Severity       string     `json:"severity"`
	Confidence     string     `json:"confidence"`
	Title          string     `json:"title"`
	Description    string     `json:"description"`
	Entity         string     `json:"entity"`
	Evidence       []Evidence `json:"evidence"`
	Recommendation string     `json:"recommendation"`
	FirstSeen      time.Time  `json:"first_seen"`
	LastSeen       time.Time  `json:"last_seen"`
	Lifecycle      string     `json:"lifecycle,omitempty"`
}

type Result struct {
	Performance    *evidence.PerformanceContext  `json:"-"`
	Intelligence   *evidence.WindowsIntelligence `json:"-"`
	Missing        evidence.Reason               `json:"-"`
	Native         *evidence.NativeCode          `json:"-"`
	Observations   []evidence.Observation        `json:"-"`
	Attempts       []evidence.Attempt            `json:"-"`
	CheckID        string                        `json:"check_id"`
	Name           string                        `json:"name"`
	Status         Status                        `json:"status"`
	Started        time.Time                     `json:"started_at"`
	Completed      time.Time                     `json:"completed_at"`
	DurationMS     int64                         `json:"duration_ms"`
	Summary        string                        `json:"summary"`
	Description    string                        `json:"description"`
	Evidence       []Evidence                    `json:"evidence,omitempty"`
	Data           any                           `json:"data,omitempty"`
	FindingIDs     []string                      `json:"finding_ids,omitempty"`
	Findings       []Finding                     `json:"-"`
	Error          string                        `json:"error,omitempty"`
	Recommendation string                        `json:"recommendation,omitempty"`
}

type Record struct {
	Extended  *evidence.Snapshot `json:"-"`
	ID        string             `json:"id"`
	Version   string             `json:"version"`
	Profile   Profile            `json:"profile"`
	Started   time.Time          `json:"started_at"`
	Completed time.Time          `json:"completed_at"`
	Status    string             `json:"status"`
	Canceled  bool               `json:"canceled"`
	Checks    []Result           `json:"checks"`
	Findings  []Finding          `json:"findings"`
}

type Progress struct {
	Profile                    Profile
	Phase                      string
	CheckID                    string
	Status                     Status
	Completed, Total, Warnings int
	Elapsed                    time.Duration
}

type Request struct {
	Profile Profile
	Scope   []string
	Include []string
	Input   Input
}

type Engine struct {
	checks  []Check
	version string
	slots   chan struct{}
	mu      sync.Mutex
	active  map[string]bool
}

func New(version string, concurrency int, checks []Check) (*Engine, error) {
	if concurrency < 1 || concurrency > 16 {
		return nil, errors.New("scan concurrency must be between 1 and 16")
	}
	e := &Engine{version: version, slots: make(chan struct{}, concurrency), active: map[string]bool{}}
	seen := map[string]bool{}
	for _, check := range checks {
		if check.ID == "" || seen[check.ID] || check.Category == "" || check.Name == "" || check.Description == "" ||
			check.Cost == "" || !check.ReadOnly || check.Run == nil || check.Timeout <= 0 {
			return nil, fmt.Errorf("invalid or duplicate read-only check %q", check.ID)
		}
		for _, profile := range check.Profiles {
			if profile == Custom || !slices.Contains(Profiles(), profile) {
				return nil, fmt.Errorf("invalid default profile for %q", check.ID)
			}
		}
		seen[check.ID] = true
		e.checks = append(e.checks, check)
	}
	return e, nil
}

func (e *Engine) Scope(req Request) ([]Check, error) {
	if !slices.Contains(Profiles(), req.Profile) {
		return nil, fmt.Errorf("unknown scan profile %q", req.Profile)
	}
	if req.Profile == Custom && len(req.Scope) == 0 {
		return nil, errors.New("custom scan requires an explicit check or group")
	}
	if req.Profile != Custom && len(req.Scope) != 0 {
		return nil, errors.New("check groups are only available for custom scans")
	}
	scope := map[string]bool{}
	for _, item := range req.Scope {
		scope[strings.TrimSpace(item)] = false
	}
	include := map[string]bool{}
	for _, item := range req.Include {
		include[strings.TrimSpace(item)] = false
	}
	var selected []Check
	for _, c := range e.checks {
		if c.ExtendedOnly && !req.Input.Extended {
			continue
		}
		choose := slices.Contains(c.Profiles, req.Profile)
		for _, key := range []string{c.ID, c.Category} {
			if _, ok := scope[key]; ok {
				scope[key], choose = true, true
			}
		}
		if _, ok := include[c.ID]; ok {
			include[c.ID], choose = true, true
		}
		if choose {
			selected = append(selected, c)
		}
	}
	for _, keys := range [][]string{req.Scope, req.Include} {
		for _, key := range keys {
			if !scope[strings.TrimSpace(key)] && !include[strings.TrimSpace(key)] {
				return nil, fmt.Errorf("unknown check or group %q", key)
			}
		}
	}
	if len(selected) == 0 {
		return nil, errors.New("profile has no registered checks")
	}
	return selected, nil
}

func (e *Engine) Checks() []Check {
	checks := slices.Clone(e.checks)
	return slices.DeleteFunc(checks, func(check Check) bool { return check.ExtendedOnly })
}

func (e *Engine) ExtendedChecks() []Check { return slices.Clone(e.checks) }

func (e *Engine) Run(ctx context.Context, req Request, progress func(Progress)) (Record, error) {
	checks, err := e.Scope(req)
	if err != nil {
		return Record{}, err
	}
	var manifest *evidence.Manifest
	if req.Input.Extended {
		manifest = expectedScope(req.Profile, checks)
	}
	var entropy [16]byte
	if _, err := rand.Read(entropy[:]); err != nil {
		return Record{}, err
	}
	record := Record{ID: hex.EncodeToString(entropy[:]), Version: e.version, Profile: req.Profile,
		Started: time.Now().UTC(), Checks: make([]Result, len(checks)), Findings: []Finding{}}
	p := Progress{Profile: req.Profile, Total: len(checks)}
	emit := func(phase, id string, status Status) {
		p.Phase, p.CheckID, p.Status, p.Elapsed = phase, id, status, time.Since(record.Started)
		if progress != nil {
			progress(p)
		}
	}
	emit("INITIALIZING", "", "")
	type event struct {
		index  int
		result *Result
	}
	jobs := make(chan int, len(checks))
	events := make(chan event, len(checks)*2)
	for i := range checks {
		jobs <- i
	}
	close(jobs)
	var workers sync.WaitGroup
	for range min(len(checks), cap(e.slots)) {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for i := range jobs {
				if ctx.Err() == nil {
					events <- event{index: i}
				}
				result := e.runCheck(ctx, checks[i], req.Input)
				events <- event{index: i, result: &result}
			}
		}()
	}
	go func() { workers.Wait(); close(events) }()
	for event := range events {
		id := checks[event.index].ID
		if event.result == nil {
			emit("RUNNING", id, "")
			continue
		}
		record.Checks[event.index] = *event.result
		p.Completed++
		if event.result.Status == Warning || len(event.result.Findings) > 0 {
			p.Warnings++
		}
		emit("CHECK_COMPLETED", id, event.result.Status)
	}
	emit("AGGREGATING", "", "")
	seen := map[string]bool{}
	usable := 0
	for i := range record.Checks {
		c := &record.Checks[i]
		if c.Status == Pass || c.Status == Info || c.Status == Warning || len(c.Evidence) != 0 || c.Data != nil {
			usable++
		} else if c.Intelligence != nil && slices.ContainsFunc(c.Intelligence.Diagnostics, func(d evidence.DiagnosticDataset) bool {
			return d.Complete || len(d.Rows) > 0
		}) {
			usable++
		}
		for _, f := range c.Findings {
			c.FindingIDs = append(c.FindingIDs, f.ID)
			if !seen[f.ID] {
				seen[f.ID] = true
				record.Findings = append(record.Findings, f)
			}
		}
	}
	record.Completed, record.Canceled = time.Now().UTC(), ctx.Err() != nil
	record.Status = "COMPLETED"
	switch {
	case record.Canceled:
		record.Status = "PARTIAL"
	case usable == 0:
		record.Status = "FAILED"
	default:
		for _, c := range record.Checks {
			if c.Status == Unavailable || c.Status == Skipped || c.Status == Error || c.Status == Timeout || c.Missing.Valid() && c.Missing != evidence.NotApplicable {
				record.Status = "PARTIAL"
				break
			}
		}
	}
	if manifest != nil {
		record.Extended = summarizeEvidence(manifest, record.Checks)
	}
	emit(record.Status, "", "")
	return record, ctx.Err()
}

func (e *Engine) runCheck(ctx context.Context, check Check, input Input) (result Result) {
	started := time.Now().UTC()
	defer func() {
		result.CheckID, result.Name, result.Description = check.ID, check.Name, check.Description
		result.Started, result.Completed, result.DurationMS = started, time.Now().UTC(), time.Since(started).Milliseconds()
		if result.Summary == "" {
			result.Summary = string(result.Status)
		}
		for i := range result.Evidence {
			if result.Evidence[i].ObservedAt.IsZero() {
				result.Evidence[i].ObservedAt = result.Completed
			}
		}
	}()
	if ctx.Err() != nil {
		return interrupted(ctx.Err())
	}
	if check.Platform != "" && check.Platform != runtime.GOOS {
		return Result{Status: Unavailable, Missing: evidence.Unsupported, Summary: "Unsupported on this platform"}
	}
	e.mu.Lock()
	if e.active[check.ID] {
		e.mu.Unlock()
		return Result{Status: Unavailable, Missing: evidence.Budget, Summary: "A collection for this check is still in progress"}
	}
	e.active[check.ID] = true
	e.mu.Unlock()
	release := func() { e.mu.Lock(); delete(e.active, check.ID); e.mu.Unlock() }
	work, cancel := context.WithTimeout(ctx, check.Timeout)
	defer cancel()
	var checkpoint Result
	var intake sync.Mutex
	work = context.WithValue(work, progressCollectorKey{}, func(result Result) {
		if work.Err() != nil {
			return
		}
		result = boundResult(result)
		intake.Lock()
		defer intake.Unlock()
		if work.Err() == nil {
			checkpoint = result
		}
	})
	select {
	case e.slots <- struct{}{}:
	case <-work.Done():
		release()
		return interrupted(work.Err())
	}
	if err := work.Err(); err != nil {
		<-e.slots
		release()
		return interrupted(err)
	}
	done := make(chan Result, 1)
	go func() {
		var result Result
		defer func() {
			if recover() != nil {
				result = Result{Status: Error, Summary: "Check collector failed", Missing: evidence.Transient}
			}
			release()
			<-e.slots
			done <- result
		}()
		result = boundResult(check.Run(work, input))
	}()
	select {
	case r := <-done:
		if r.Status == "" {
			r.Status = Error
		}
		return r
	case <-work.Done():
		select {
		case r := <-done:
			return r
		default:
			intake.Lock()
			partial := checkpoint
			intake.Unlock()
			interruption := interrupted(work.Err())
			partial.Status, partial.Error, partial.Missing = interruption.Status, interruption.Error, interruption.Missing
			if partial.Summary == "" {
				partial.Summary = interruption.Summary
			}
			return partial
		}
	}
}

func boundResult(result Result) Result {
	if len(result.Evidence) > 256 {
		result.Evidence = result.Evidence[:256]
	}
	for i := range result.Evidence {
		if len(result.Evidence[i].Value) > 16<<10 {
			result.Evidence[i].Value = result.Evidence[i].Value[:16<<10] + "… [truncated]"
		}
	}
	if result.Data != nil {
		raw, err := json.Marshal(result.Data)
		if err != nil || len(raw) > 1<<20 {
			result.Data = nil
			result.Status = Unavailable
			result.Missing = evidence.Malformed
			if err == nil {
				result.Missing = evidence.Budget
			}
			result.Evidence = append(result.Evidence, Evidence{Source: "scan engine", Value: "Collected values exceeded the check’s output budget or could not be serialized"})
		}
	}
	return result
}

func interrupted(err error) Result {
	if errors.Is(err, context.DeadlineExceeded) {
		return Result{Status: Timeout, Missing: evidence.Timeout, Summary: "Check deadline exceeded", Error: err.Error()}
	}
	return Result{Status: Skipped, Missing: evidence.Canceled, Summary: "Scan interrupted", Error: err.Error()}
}
