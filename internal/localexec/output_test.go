// SPDX-License-Identifier: GPL-3.0-only

package localexec

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestOutputCapsBothStreams(t *testing.T) {
	t.Setenv("NACHT_TEST_LOCAL_OUTPUT", "1")
	cmd := exec.Command(os.Args[0], "-test.run=^TestLocalOutputHelper$")
	stdout, stderr, err := Output(cmd, 32)
	if len(stdout) != 32 || len(stderr) != 2048 || err == nil || !strings.Contains(err.Error(), "exceeded") {
		t.Fatalf("stdout=%d stderr=%d err=%v", len(stdout), len(stderr), err)
	}
}

func TestLocalOutputHelper(t *testing.T) {
	if os.Getenv("NACHT_TEST_LOCAL_OUTPUT") != "1" {
		return
	}
	fmt.Fprint(os.Stdout, strings.Repeat("x", 8192))
	fmt.Fprint(os.Stderr, strings.Repeat("y", 8192))
	os.Exit(0)
}
