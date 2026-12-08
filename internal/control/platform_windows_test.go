// SPDX-License-Identifier: GPL-3.0-only

package control

import (
	"context"
	"errors"
	"testing"

	"golang.org/x/sys/windows"
)

func TestSCMStatusAndPermissionMapping(t *testing.T) {
	for code, expected := range map[uint32]string{
		windows.SERVICE_STOPPED: "stopped", windows.SERVICE_START_PENDING: "starting",
		windows.SERVICE_RUNNING: "running", windows.SERVICE_PAUSED: "paused",
	} {
		if got := stateName(code); got != expected {
			t.Fatalf("state %d=%q", code, got)
		}
	}
	if !errors.Is(windowsError(windows.ERROR_ACCESS_DENIED), ErrPermission) {
		t.Fatal("access denied is not classified")
	}
	if _, err := (Native{}).Service(context.Background(), "*.service"); err == nil {
		t.Fatal("wildcard reached SCM")
	}
}

func TestWindowsReadOnlyPolicy(t *testing.T) {
	ctx := context.Background()
	p, log := &fakePlatform{}, &fakeAudit{}
	m := Manager{p, log}
	for _, kind := range []Kind{Terminate, Force, Start, Stop, Restart, "unknown"} {
		request := Request{Kind: kind}
		if _, err := (Native{}).Prepare(ctx, request); !errors.Is(err, ErrReadOnly) {
			t.Fatalf("native %s: %v", kind, err)
		}
		if _, err := m.Preview(ctx, request); !errors.Is(err, ErrReadOnly) {
			t.Fatalf("preview %s: %v", kind, err)
		}
		if err := m.Execute(ctx, Plan{request: request, verified: true}, true); !errors.Is(err, ErrReadOnly) {
			t.Fatalf("execute %s: %v", kind, err)
		}
	}
	if p.opened != 0 || p.ran != 0 || len(log.events) != 0 {
		t.Fatalf("Windows operation reached a backend: %+v %+v", p, log)
	}
}
