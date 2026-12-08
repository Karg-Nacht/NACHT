// SPDX-License-Identifier: GPL-3.0-only

package processes

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestHandleCountUsesExactProcessInstance(t *testing.T) {
	ctx := context.Background()
	boot, err := BootIdentifier()
	if err != nil {
		t.Skipf("boot identity unavailable: %v", err)
	}
	pid := uint32(os.Getpid())
	identity := ObserveIdentity(ctx, pid, boot)
	if identity.Identity == nil {
		t.Fatal(identity)
	}
	count, ok := ObserveHandleCount(ctx, pid, identity.Identity.Created, boot)
	if !ok || count.ID != identity.Identity.ID || count.Count == 0 {
		t.Fatal(count, ok)
	}
	if _, ok := ObserveHandleCount(ctx, pid, identity.Identity.Created.Add(-time.Second), boot); ok {
		t.Fatal("incorrect creation time was accepted")
	}
}
