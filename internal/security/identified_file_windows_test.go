// SPDX-License-Identifier: GPL-3.0-only

package security

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"nacht/internal/evidence"
)

func TestIdentifiedFileUsesCurrentHandleAndHonorsHashBudget(t *testing.T) {
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	payload, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "benign.exe")
	if err = os.WriteFile(path, payload, 0600); err != nil {
		t.Fatal(err)
	}
	var cache FileCache
	ctx := context.Background()
	capped, bytes := cache.InspectIdentified(ctx, path, 1, false)
	if capped.SHA256 != "" || capped.LocalIdentity == "" || capped.HashIssue != evidence.Budget || bytes != 0 {
		t.Fatal(capped, bytes)
	}
	first, bytes := cache.InspectIdentified(ctx, path, int64(len(payload)), false)
	if first.LocalIdentity != capped.LocalIdentity || first.SHA256 != fmt.Sprintf("%x", sha256.Sum256(payload)) || bytes != int64(len(payload)) {
		t.Fatal(first, bytes)
	}
	replacement := filepath.Join(filepath.Dir(path), "second.exe")
	payload[len(payload)-1] ^= 0x5a
	if err = os.WriteFile(replacement, payload, 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.Rename(replacement, path); err != nil {
		t.Fatal(err)
	}
	second, bytes := cache.InspectIdentified(ctx, path, int64(len(payload)), false)
	if second.LocalIdentity == "" || second.LocalIdentity == first.LocalIdentity ||
		second.SHA256 != fmt.Sprintf("%x", sha256.Sum256(payload)) || bytes != int64(len(payload)) {
		t.Fatal(second, bytes)
	}
}
