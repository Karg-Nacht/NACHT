// SPDX-License-Identifier: GPL-3.0-only

package control

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"nacht/internal/processes"
)

type fakePlatform struct {
	err, runErr       error
	opened, ran, shut int
}

func (*fakePlatform) Services(context.Context) ([]Service, error)      { return nil, nil }
func (*fakePlatform) Service(context.Context, string) (Service, error) { return Service{}, nil }
func (*fakePlatform) ServiceCapability(context.Context) error          { return nil }
func (*fakePlatform) Permission() string                               { return "test" }
func (p *fakePlatform) Prepare(context.Context, Request) (Prepared, error) {
	p.opened++
	if p.err != nil {
		return nil, p.err
	}
	return prepared{run: func(context.Context) error { p.ran++; return p.runErr }, close: func() { p.shut++ }}, nil
}

type fakeAudit struct {
	events []Event
	err    error
}

func (a *fakeAudit) Record(e Event) error {
	a.events = append(a.events, e)
	return a.err
}

func TestOperationConfirmationAuditAndCleanup(t *testing.T) {
	if ReadOnly {
		t.Skip("legacy Linux policy")
	}
	p, log := &fakePlatform{}, &fakeAudit{}
	m := Manager{p, log}
	ctx := context.Background()
	plan, err := m.Preview(ctx, Request{Kind: Start, Service: "sample.service"})
	if err != nil || plan.Permission != "verified" || p.opened != 1 || p.shut != 1 {
		t.Fatalf("plan=%+v platform=%+v err=%v", plan, p, err)
	}
	if err := m.Execute(ctx, plan, false); !errors.Is(err, ErrConfirmation) || p.ran != 0 {
		t.Fatalf("unconfirmed execution: %v", err)
	}
	if err := m.Execute(ctx, plan, true); err != nil || p.ran != 1 || p.opened != 2 || p.shut != 2 {
		t.Fatalf("platform=%+v err=%v", p, err)
	}
	if len(log.events) != 2 || log.events[0].Result != "started" || log.events[1].Result != "completed" ||
		log.events[1].Target != "sample.service" || log.events[1].Time.IsZero() {
		t.Fatalf("events=%+v", log.events)
	}
}

func TestOperationRevalidationAndAuditFailure(t *testing.T) {
	if ReadOnly {
		t.Skip("legacy Linux policy")
	}
	p, log := &fakePlatform{}, &fakeAudit{}
	m := Manager{p, log}
	ctx := context.Background()
	plan, err := m.Preview(ctx, Request{Kind: Restart, Service: "a.service"})
	if err != nil {
		t.Fatal(err)
	}
	p.err = ErrPermission
	if err := m.Execute(ctx, plan, true); !errors.Is(err, ErrPermission) || p.ran != 0 ||
		len(log.events) != 1 || log.events[0].Permission != "denied" {
		t.Fatalf("platform=%+v audit=%+v err=%v", p, log, err)
	}
	p.err, log.err = nil, errors.New("disk full")
	if err := m.Execute(ctx, plan, true); err == nil || !strings.Contains(err.Error(), "audit log") || p.ran != 0 {
		t.Fatalf("platform=%+v err=%v", p, err)
	}
}

func TestUnsafeProcessAndServiceTargetsRejected(t *testing.T) {
	now := time.Now()
	p := &fakePlatform{}
	m := Manager{p, &fakeAudit{}}
	for _, request := range []Request{
		{Kind: Terminate, Process: processes.Entry{PID: int32(os.Getpid()), Started: &now}},
		{Kind: Force, Process: processes.Entry{PID: 90000, Name: "lsass.EXE", Started: &now}},
		{Kind: Terminate, Process: processes.Entry{PID: 90001}},
		{Kind: Stop, Service: "*.service"},
		{Kind: Start, Service: "--all"},
		{Kind: Restart, Service: "a\x00b"},
	} {
		if _, err := m.Preview(context.Background(), request); err == nil {
			t.Fatalf("request should be rejected: %+v", request)
		}
	}
	if p.opened != 0 {
		t.Fatal("unsafe targets reached the adapter")
	}
}
