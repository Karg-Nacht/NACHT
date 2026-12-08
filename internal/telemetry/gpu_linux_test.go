// SPDX-License-Identifier: GPL-3.0-only

package telemetry

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestNvidiaQueryWithLocalFixture(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nvidia-smi")
	script := "#!/bin/sh\n[ \"$#\" -eq 2 ] || exit 7\n[ \"$2\" = --format=csv,noheader,nounits ] || exit 8\n" +
		"printf '%s\\n' 'GPU-fixture, Fixture, Driver, 0, 100, 25, 75, N/A, 0, 25.0, 900, 600'\n"
	if err := os.WriteFile(path, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	results, err := queryNvidia(context.Background(), path)
	if err != nil || len(results) != 1 || results[0].ID != "GPU-fixture" || results[0].Usage.Value == nil ||
		*results[0].Usage.Value != 0 || results[0].Temperature.Value != nil {
		t.Fatalf("results=%+v err=%v", results, err)
	}
}
