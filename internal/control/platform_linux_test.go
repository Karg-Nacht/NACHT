// SPDX-License-Identifier: GPL-3.0-only

package control

import (
	"context"
	"errors"
	"os"
	"testing"

	"nacht/internal/processes"
)

func TestSystemdParsingAndNames(t *testing.T) {
	services := parseSystemdServices("demo.service enabled enabled\nother.service disabled disabled",
		"demo.service loaded active running Demo daemon\nhelper.service loaded failed failed Helper")
	if len(services) != 3 || services[0].DisplayName != "Demo daemon" || services[0].Status != "active (running)" ||
		services[2].Status != "not loaded" {
		t.Fatalf("services=%+v", services)
	}
	if got, err := systemdName("worker@one"); got != "worker@one.service" || err != nil {
		t.Fatalf("service=%q err=%v", got, err)
	}
	for _, name := range []string{"a*.service", "worker@.service", "docker.socket"} {
		if _, err := systemdName(name); err == nil {
			t.Fatalf("accepted unsafe name %q", name)
		}
	}
}

func TestLinuxAdapterProtectsSelf(t *testing.T) {
	_, err := (Native{}).Prepare(context.Background(), Request{Kind: Force, Process: processes.Entry{PID: int32(os.Getpid())}})
	if !errors.Is(err, ErrProtected) {
		t.Fatalf("err=%v", err)
	}
}
