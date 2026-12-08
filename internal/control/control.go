// SPDX-License-Identifier: GPL-3.0-only

package control

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode"

	"nacht/internal/processes"
)

var (
	ErrReadOnly     = errors.New("READ_ONLY_MODE: NACHT permits read-only inspection on Windows. No changes were made.")
	ErrPermission   = errors.New("permission denied")
	ErrUnsupported  = errors.New("operation unsupported")
	ErrProtected    = errors.New("protected process")
	ErrIdentity     = errors.New("process identity changed or could not be verified")
	ErrConfirmation = errors.New("explicit confirmation required")
)

type Kind string

const (
	Terminate Kind = "process.terminate"
	Force     Kind = "process.force-terminate"
	Start     Kind = "service.start"
	Stop      Kind = "service.stop"
	Restart   Kind = "service.restart"
)

type Service struct {
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	Status      string `json:"status"`
	StartType   string `json:"start_type"`
	PID         uint32 `json:"pid,omitempty"`
}

type Request struct {
	Kind    Kind
	Process processes.Entry
	Service string
}

type Plan struct {
	request    Request
	verified   bool
	Operation  Kind
	Target     string
	Impact     string
	Permission string
	Process    *processes.Entry
}

type Prepared interface {
	Run(context.Context) error
	Close()
	Target() string
}

type Platform interface {
	Services(context.Context) ([]Service, error)
	Service(context.Context, string) (Service, error)
	ServiceCapability(context.Context) error
	Permission() string
	Prepare(context.Context, Request) (Prepared, error)
}

type Event struct {
	Time       time.Time `json:"timestamp"`
	Operation  Kind      `json:"operation"`
	Target     string    `json:"target"`
	Result     string    `json:"result"`
	Permission string    `json:"permission"`
	Error      string    `json:"error,omitempty"`
}

type Auditor interface{ Record(Event) error }

type Manager struct {
	Platform Platform
	Audit    Auditor
}

func describe(r Request) (Plan, error) {
	p := Plan{request: r, Operation: r.Kind, Permission: "unchecked"}
	switch r.Kind {
	case Terminate, Force:
		if r.Process.Started != nil {
			start := *r.Process.Started
			p.request.Process.Started = &start
		}
		entry := r.Process
		p.Process = &entry
		p.Target = strconv.FormatInt(int64(r.Process.PID), 10)
		p.Impact = "Requests process exit. Unsaved work may be lost."
		if r.Kind == Force {
			p.Impact = "Ends the process immediately. Unsaved work may be lost."
		}
		if r.Process.PID <= 0 {
			return p, errors.New("PID must be greater than zero")
		}
		if protectedProcess(r.Process) {
			return p, ErrProtected
		}
		if r.Process.Started == nil {
			return p, ErrIdentity
		}
	case Start, Stop, Restart:
		p.Target = r.Service
		if err := ValidateServiceName(r.Service); err != nil {
			return p, err
		}
		p.Impact = "Starts the service and may start its dependencies."
		if r.Kind == Stop {
			p.Impact = "Stops the service. Dependent work may be interrupted."
		}
		if r.Kind == Restart {
			p.Impact = "Stops and starts the service. Active work may be interrupted."
		}
	default:
		return p, errors.New("unknown operation")
	}
	return p, nil
}

func ValidateServiceName(name string) error {
	if name == "" || len(name) > 256 || strings.HasPrefix(name, "-") || strings.TrimSpace(name) != name {
		return errors.New("enter an exact service name")
	}
	for _, r := range name {
		if unicode.IsControl(r) || strings.ContainsRune("/\\*?[]", r) {
			return errors.New("enter an exact service name without wildcards or path separators")
		}
	}
	return nil
}

func protectedProcess(p processes.Entry) bool {
	if p.PID <= 4 || p.PID == int32(os.Getpid()) || p.PID == int32(os.Getppid()) {
		return true
	}
	switch strings.ToLower(strings.TrimSuffix(strings.ToLower(p.Name), ".exe")) {
	case "system", "registry", "secure system", "memory compression", "smss", "csrss",
		"wininit", "winlogon", "services", "lsass", "lsaiso", "init", "systemd", "kthreadd":
		return true
	}
	return false
}

func (m Manager) Preview(ctx context.Context, r Request) (Plan, error) {
	if ReadOnly {
		return Plan{}, ErrReadOnly
	}
	p, err := describe(r)
	if err != nil {
		return p, m.recordFailure(p, err)
	}
	guard, err := m.Platform.Prepare(ctx, r)
	if err != nil {
		return p, m.recordFailure(p, err)
	}
	defer guard.Close()
	if target := guard.Target(); target != "" && p.Process == nil {
		p.Target, p.request.Service = target, target
	}
	p.Permission, p.verified = "verified", true
	return p, nil
}

func (m Manager) Execute(ctx context.Context, p Plan, confirmed bool) error {
	if ReadOnly {
		return ErrReadOnly
	}
	if !confirmed {
		return ErrConfirmation
	}
	if !p.verified {
		return errors.New("operation needs a verified preview")
	}
	// Re-derive authority from the private request and hold the native target
	// open from the second validation until execution finishes.
	canonical, err := describe(p.request)
	if err != nil {
		return m.recordFailure(canonical, err)
	}
	guard, err := m.Platform.Prepare(ctx, p.request)
	if err != nil {
		return m.recordFailure(canonical, err)
	}
	defer guard.Close()
	if target := guard.Target(); target != "" && canonical.Process == nil && target != canonical.Target {
		return m.recordFailure(canonical, fmt.Errorf("service identity changed from %q to %q", canonical.Target, target))
	}
	if err := ctx.Err(); err != nil {
		return m.recordFailure(canonical, err)
	}
	canonical.Permission = "verified"
	if err := m.record(canonical, "started", nil); err != nil {
		return fmt.Errorf("operation was not executed because the audit log could not be written: %w", err)
	}
	err = guard.Run(ctx)
	result := "completed"
	if err != nil {
		result = "failed"
		if errors.Is(err, ErrPermission) {
			canonical.Permission = "denied"
		}
	}
	if auditErr := m.record(canonical, result, err); auditErr != nil {
		return errors.Join(err, fmt.Errorf("operation result %s but audit completion failed: %w", result, auditErr))
	}
	return err
}

func (m Manager) recordFailure(p Plan, err error) error {
	if errors.Is(err, ErrPermission) {
		p.Permission = "denied"
	}
	return errors.Join(err, m.record(p, "rejected", err))
}

func (m Manager) record(p Plan, result string, err error) error {
	if m.Audit == nil {
		return errors.New("audit log unavailable")
	}
	e := Event{Time: time.Now().UTC(), Operation: p.Operation, Target: p.Target, Result: result, Permission: p.Permission}
	if err != nil {
		e.Error = err.Error()
	}
	return m.Audit.Record(e)
}

type prepared struct {
	target string
	run    func(context.Context) error
	close  func()
}

func (p prepared) Target() string                { return p.target }
func (p prepared) Run(ctx context.Context) error { return p.run(ctx) }
func (p prepared) Close() {
	if p.close != nil {
		p.close()
	}
}
