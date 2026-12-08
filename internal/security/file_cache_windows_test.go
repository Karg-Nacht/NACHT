// SPDX-License-Identifier: GPL-3.0-only

package security

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestFileInspectionCacheKeepsVersionAndHashPolicy(t *testing.T) {
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	payload, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "cache-fixture.exe")
	if err := os.WriteFile(path, payload, 0600); err != nil {
		t.Fatal(err)
	}
	var cache FileCache
	ctx := context.Background()
	without, _ := cache.Inspect(ctx, path, 0, true)
	first, charged := cache.Inspect(ctx, path, int64(len(payload)), true)
	if without.SHA256 != "" || first.SHA256 == "" || charged != int64(len(payload)) {
		t.Fatalf("cache conflated hash policies: %q, %q, %d", without.SHA256, first.SHA256, charged)
	}
	if first.Signature != "unavailable" {
		hit, charged := cache.Inspect(ctx, path, int64(len(payload)), true)
		if hit.SHA256 != first.SHA256 || charged != 0 {
			t.Fatalf("same-file reuse failed: %q, %d", hit.SHA256, charged)
		}
	}
	// Same-length replacement at the same path must have a new file key.
	replacement := filepath.Join(filepath.Dir(path), "replacement.exe")
	payload[len(payload)-1] ^= 0x55
	if err := os.WriteFile(replacement, payload, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(replacement, path); err != nil {
		t.Fatal(err)
	}
	second, charged := cache.Inspect(ctx, path, int64(len(payload)), true)
	if second.SHA256 == "" || second.SHA256 == first.SHA256 || charged != int64(len(payload)) {
		t.Fatalf("a replacement reused incompatible trust evidence: %q, %q, %d", first.SHA256, second.SHA256, charged)
	}
}
