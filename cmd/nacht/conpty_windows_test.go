// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
	"unsafe"

	ps "github.com/shirou/gopsutil/v4/process"
	"golang.org/x/sys/windows"
)

func TestPortableConPTY(t *testing.T) {
	binary := os.Getenv("NACHT_CONPTY_BINARY")
	if binary == "" {
		t.Skip("set NACHT_CONPTY_BINARY to a Windows build to test interactive launch")
	}
	binary, err := filepath.Abs(binary)
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	t.Setenv("APPDATA", filepath.Join(home, "roaming"))
	t.Setenv("LOCALAPPDATA", filepath.Join(home, "local"))
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("WT_SESSION", "nacht-conpty-test")

	inputRead, input := conptyPipe(t)
	output, outputWrite := conptyPipe(t)
	var console windows.Handle
	if err := windows.CreatePseudoConsole(windows.Coord{X: 120, Y: 36}, windows.Handle(inputRead.Fd()), windows.Handle(outputWrite.Fd()), 0, &console); err != nil {
		t.Fatal(err)
	}
	defer windows.ClosePseudoConsole(console)
	inputRead.Close()
	outputWrite.Close()

	var log bytes.Buffer
	var mu sync.Mutex
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := output.Read(buf)
			mu.Lock()
			if log.Len() < 2<<20 {
				log.Write(buf[:n])
			}
			mu.Unlock()
			if err != nil {
				return
			}
		}
	}()
	start := func() windows.ProcessInformation {
		attrs, err := windows.NewProcThreadAttributeList(1)
		if err != nil {
			t.Fatal(err)
		}
		defer attrs.Delete()
		// This attribute takes the console handle value in lpValue, not its address.
		value := *(*unsafe.Pointer)(unsafe.Pointer(&console))
		if err := attrs.Update(windows.PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE, value, unsafe.Sizeof(console)); err != nil {
			t.Fatal(err)
		}
		info := windows.StartupInfoEx{ProcThreadAttributeList: attrs.List()}
		info.Cb = uint32(unsafe.Sizeof(info))
		// Null standard handles let ConPTY attach its console even when go test is redirected.
		info.Flags = windows.STARTF_USESTDHANDLES
		var process windows.ProcessInformation
		image, err := windows.UTF16PtrFromString(binary)
		if err != nil {
			t.Fatal(err)
		}
		if err := windows.CreateProcess(image, nil, nil, nil, false, windows.EXTENDED_STARTUPINFO_PRESENT, nil, nil, &info.StartupInfo, &process); err != nil {
			t.Fatal(err)
		}
		return process
	}
	process := start()
	defer windows.CloseHandle(process.Process)
	defer windows.CloseHandle(process.Thread)
	defer func() { _, _ = io.WriteString(input, "q") }()

	waitFor := func(markers ...string) {
		t.Helper()
		deadline := time.Now().Add(12 * time.Second)
		for time.Now().Before(deadline) {
			mu.Lock()
			s := log.String()
			mu.Unlock()
			found := true
			for _, mark := range markers {
				found = found && strings.Contains(s, mark)
			}
			if found {
				return
			}
			time.Sleep(25 * time.Millisecond)
		}
		mu.Lock()
		defer mu.Unlock()
		body := log.String()
		t.Fatalf("missing %q in ConPTY output (%d bytes): %q", markers, len(body), body[:min(len(body), 1600)])
	}
	waitFor("NACHT", "Overview", "■")
	if os.Getenv("NACHT_PROFILE_MONITOR") != "" {
		p, err := ps.NewProcess(int32(process.ProcessId))
		if err != nil {
			t.Fatal(err)
		}
		a, err := p.Times()
		if err != nil {
			t.Fatal(err)
		}
		wall := time.Now()
		peakRSS := uint64(0)
		for range 5 {
			time.Sleep(time.Second)
			memory, err := p.MemoryInfo()
			if err != nil {
				t.Fatal(err)
			}
			peakRSS = max(peakRSS, memory.RSS)
		}
		b, err := p.Times()
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("Idle monitoring over %.1f s: %.2f%% of one CPU, peak RSS %.1f MiB", time.Since(wall).Seconds(),
			100*((b.User-a.User)+(b.System-a.System))/time.Since(wall).Seconds(), float64(peakRSS)/(1<<20))
	}
	if os.Getenv("NACHT_CONPTY_INTELLIGENCE") == "1" {
		if _, err := io.WriteString(input, "\x1b[D"); err != nil {
			t.Fatal(err)
		}
		waitFor("INTELLIGENCE", "Press r to analyze")
		if _, err := io.WriteString(input, "\x1b[C"); err != nil {
			t.Fatal(err)
		}
	}
	if err := windows.ResizePseudoConsole(console, windows.Coord{X: 46, Y: 13}); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(input, "\x1b[C"); err != nil {
		t.Fatal(err)
	}
	waitFor("Diagnostics", "SCAN PROFILES")
	if err := windows.ResizePseudoConsole(console, windows.Coord{X: 90, Y: 23}); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(input, "\r"); err != nil {
		t.Fatal(err)
	}
	waitFor("SCAN RESULTS")
	if _, err := io.WriteString(input, "q"); err != nil {
		t.Fatal(err)
	}
	status, err := windows.WaitForSingleObject(process.Process, 5000)
	if err != nil || status != windows.WAIT_OBJECT_0 {
		t.Fatalf("dashboard did not exit: %d %v", status, err)
	}
	var exit uint32
	if err := windows.GetExitCodeProcess(process.Process, &exit); err != nil || exit != 0 {
		t.Fatalf("dashboard exit=%d, %v", exit, err)
	}
	if _, err := os.Stat(filepath.Join(home, "roaming", "nacht", "config.toml")); err != nil {
		t.Fatal(err)
	}
}

func conptyPipe(t *testing.T) (*os.File, *os.File) {
	t.Helper()
	var read, write windows.Handle
	if err := windows.CreatePipe(&read, &write, nil, 0); err != nil {
		t.Fatal(err)
	}
	r, w := os.NewFile(uintptr(read), "conpty-reader"), os.NewFile(uintptr(write), "conpty-writer")
	t.Cleanup(func() {
		if err := errors.Join(r.Close(), w.Close()); err != nil && !errors.Is(err, os.ErrClosed) {
			t.Log(err)
		}
	})
	return r, w
}
