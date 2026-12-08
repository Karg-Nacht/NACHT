// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"nacht/internal/intelligence"
	"nacht/internal/scan"
)

func TestConPTYChild(t *testing.T) {
	if os.Getenv("NACHT_CONPTY_CHILD") == "1" {
		i := slices.Index(os.Args, "--")
		os.Args = append(os.Args[:1], os.Args[i+1:]...)
		consoleIn, err := os.OpenFile("CONIN$", os.O_RDWR, 0)
		if err != nil {
			t.Fatal(err)
		}
		consoleOut, err := os.OpenFile("CONOUT$", os.O_RDWR, 0)
		if err != nil {
			t.Fatal(err)
		}
		os.Stdin, os.Stdout, os.Stderr = consoleIn, consoleOut, consoleOut
		for handle, file := range map[uint32]*os.File{windows.STD_INPUT_HANDLE: consoleIn, windows.STD_OUTPUT_HANDLE: consoleOut, windows.STD_ERROR_HANDLE: consoleOut} {
			if err := windows.SetStdHandle(handle, windows.Handle(file.Fd())); err != nil {
				t.Fatal(err)
			}
		}
		if len(os.Args) > 2 && os.Args[1] == "--binary" {
			process := exec.Command(os.Args[2], os.Args[3:]...)
			process.Stdin, process.Stdout, process.Stderr = consoleIn, consoleOut, consoleOut
			interrupts := make(chan os.Signal, 1)
			signal.Notify(interrupts, os.Interrupt)
			defer signal.Stop(interrupts)
			if err := process.Run(); err != nil {
				if failure, ok := err.(*exec.ExitError); ok {
					os.Exit(failure.ExitCode())
				}
				t.Fatal(err)
			}
			os.Exit(0)
		}
		main()
	}
}

type conPTY struct {
	input   *os.File
	handle  windows.Handle
	process windows.Handle
	ready   chan struct{}
	mu      sync.Mutex
	output  string
}

func startConPTY(t *testing.T, binary string, arguments ...string) *conPTY {
	t.Helper()
	in, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { in.Close(); writer.Close() })
	reader, out, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { reader.Close(); out.Close() })
	p := &conPTY{input: writer, ready: make(chan struct{}, 1)}
	if err := windows.CreatePseudoConsole(windows.Coord{X: 120, Y: 29}, windows.Handle(in.Fd()), windows.Handle(out.Fd()), 0, &p.handle); err != nil {
		t.Fatal(err)
	}
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := reader.Read(buf)
			if n != 0 {
				p.mu.Lock()
				p.output += string(buf[:n])
				if len(p.output) > 256<<10 {
					p.output = p.output[len(p.output)-(256<<10):]
				}
				p.mu.Unlock()
				select {
				case p.ready <- struct{}{}:
				default:
				}
			}
			if err != nil {
				return
			}
		}
	}()
	t.Cleanup(func() { windows.ClosePseudoConsole(p.handle) })
	in.Close()
	out.Close()
	attributes, err := windows.NewProcThreadAttributeList(1)
	if err != nil {
		t.Fatal(err)
	}
	defer attributes.Delete()
	// The Win32 attribute takes the console handle's value.
	console := *(*unsafe.Pointer)(unsafe.Pointer(&p.handle))
	if err := attributes.Update(windows.PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE, console, unsafe.Sizeof(p.handle)); err != nil {
		t.Fatal(err)
	}
	if binary != "" {
		arguments = append([]string{"--binary", binary}, arguments...)
	}
	binary, err = os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	arguments = append([]string{"-test.run=^TestConPTYChild$", "--"}, arguments...)
	exe, err := windows.UTF16PtrFromString(binary)
	if err != nil {
		t.Fatal(err)
	}
	line, err := windows.UTF16PtrFromString(windows.ComposeCommandLine(append([]string{binary}, arguments...)))
	if err != nil {
		t.Fatal(err)
	}
	si := windows.StartupInfoEx{StartupInfo: windows.StartupInfo{Cb: uint32(unsafe.Sizeof(windows.StartupInfoEx{}))},
		ProcThreadAttributeList: attributes.List()}
	var process windows.ProcessInformation
	if err := windows.CreateProcess(exe, line, nil, nil, false, windows.EXTENDED_STARTUPINFO_PRESENT, nil, nil, &si.StartupInfo, &process); err != nil {
		t.Fatal(err)
	}
	windows.CloseHandle(process.Thread)
	p.process = process.Process
	t.Cleanup(func() { windows.CloseHandle(process.Process) })
	return p
}

func (p *conPTY) key(t *testing.T, key string) {
	t.Helper()
	if _, err := p.input.WriteString(key); err != nil {
		t.Fatal(err)
	}
}

func (p *conPTY) wait(t *testing.T, token string) {
	t.Helper()
	timer := time.NewTimer(12 * time.Second)
	defer timer.Stop()
	for {
		p.mu.Lock()
		index := strings.Index(p.output, token)
		if index >= 0 {
			p.output = p.output[index+len(token):]
		}
		p.mu.Unlock()
		if index >= 0 {
			return
		}
		select {
		case <-p.ready:
		case <-timer.C:
			state, _ := windows.WaitForSingleObject(p.process, 0)
			t.Fatalf("ConPTY did not show %q, process wait state %d", token, state)
		}
	}
}

func (p *conPTY) exit(t *testing.T, code uint32) {
	t.Helper()
	state, err := windows.WaitForSingleObject(p.process, 10000)
	if state != windows.WAIT_OBJECT_0 || err != nil {
		t.Fatalf("ConPTY exit wait: %d %v", state, err)
	}
	var dropped uint32
	if err := windows.GetExitCodeProcess(p.process, &dropped); err != nil || dropped != code {
		t.Fatalf("ConPTY exit: %d, want %d (%v)", dropped, code, err)
	}
}

func conPTYProfile(t *testing.T, root string) {
	t.Helper()
	t.Setenv("APPDATA", root)
	t.Setenv("LOCALAPPDATA", root)
	t.Setenv("NACHT_CONPTY_CHILD", "1")
}

func TestConPTYInteractiveScan(t *testing.T) {
	conPTYProfile(t, t.TempDir())
	p := startConPTY(t, "")
	p.wait(t, "NACHT")
	p.key(t, "\x1b[C")
	p.wait(t, "SCAN PROFILES")
	if err := windows.ResizePseudoConsole(p.handle, windows.Coord{X: 84, Y: 19}); err != nil {
		t.Fatal(err)
	}
	p.key(t, "\x1b[B\x1b[B\x1b[B\r")
	p.wait(t, "PERFORMANCE SCAN")
	p.key(t, "\x03")
	p.wait(t, "SCAN RESULTS")
	p.key(t, "\r")
	p.wait(t, "check.execution")
	p.key(t, "\x1b")
	p.wait(t, "SCAN RESULTS")
	p.key(t, "q")
	p.exit(t, 0)
}

func TestWave041ConPTYIntelligence(t *testing.T) {
	root := t.TempDir()
	conPTYProfile(t, root)
	store := intelligence.Store{State: filepath.Join(root, "nacht", "state")}
	now := time.Now().UTC()
	_, err := store.Analyze(context.Background(), scan.Record{ID: strings.Repeat("a", 32), Status: "PARTIAL",
		Started: now.Add(-time.Second), Completed: now}, intelligence.Capture{})
	if err != nil {
		t.Fatal(err)
	}
	p := startConPTY(t, os.Getenv("NACHT_CONPTY_BINARY"))
	p.wait(t, "NACHT")
	p.wait(t, "■")
	p.key(t, "\x1b[D")
	p.wait(t, "Latest analysis")
	for _, size := range []windows.Coord{{X: 80, Y: 24}, {X: 100, Y: 30}, {X: 120, Y: 40}, {X: 160, Y: 50}, {X: 200, Y: 60}, {X: 80, Y: 24}} {
		if err := windows.ResizePseudoConsole(p.handle, size); err != nil {
			t.Fatal(err)
		}
		p.key(t, "?")
		p.wait(t, "KEYBOARD")
		p.key(t, "\x1b")
		p.wait(t, "Latest analysis")
	}
	p.key(t, "\x1b[F\r")
	p.wait(t, "No eligible target to evaluate")
	p.key(t, "\x1b")
	p.wait(t, "Latest analysis")
	p.key(t, "\x1b[Z")
	p.wait(t, "[Services]")
	p.key(t, "\t")
	p.wait(t, "Latest analysis")
	p.key(t, "r")
	p.wait(t, "Collecting evidence")
	p.key(t, "\x03")
	p.wait(t, "Latest analysis")
	p.key(t, "q")
	p.exit(t, 0)
}

func TestWave05ConPTYHardware(t *testing.T) {
	conPTYProfile(t, t.TempDir())
	p := startConPTY(t, os.Getenv("NACHT_CONPTY_BINARY"))
	p.wait(t, "NACHT")
	p.key(t, strings.Repeat("\x1b[D", 6))
	p.wait(t, "Health & coverage")
	for _, size := range []windows.Coord{{X: 80, Y: 24}, {X: 100, Y: 30}, {X: 120, Y: 40}, {X: 160, Y: 50}, {X: 200, Y: 60}, {X: 80, Y: 24}} {
		if err := windows.ResizePseudoConsole(p.handle, size); err != nil {
			t.Fatal(err)
		}
		p.key(t, "\x1b[H\x1b[B\r")
		p.wait(t, "Cores / threads")
		p.key(t, "\x1b")
		p.wait(t, "Health & coverage")
	}
	p.key(t, "q")
	p.exit(t, 0)
}

func TestConPTYInterruptAndOptionalTimings(t *testing.T) {
	run := func(t *testing.T, binary string) float64 {
		p := startConPTY(t, binary, "scan", "performance", "--duration", "30s", "--progress", "--json")
		p.wait(t, "performance RUNNING")
		start := time.Now()
		p.key(t, "\x03")
		p.exit(t, 130)
		elapsed := float64(time.Since(start)) / float64(time.Millisecond)
		p.wait(t, `"canceled": true`)
		return elapsed
	}
	baseline, candidate := os.Getenv("NACHT_CANCEL_BASELINE"), os.Getenv("NACHT_CANCEL_CANDIDATE")
	if baseline == "" || candidate == "" {
		conPTYProfile(t, t.TempDir())
		run(t, "")
		return
	}
	for i := range 30 {
		runners := []struct{ label, path string }{{"baseline", baseline}, {"candidate", candidate}}
		if i%2 == 1 {
			slices.Reverse(runners)
		}
		for _, runner := range runners {
			dir, err := filepath.Abs(runner.path)
			if err != nil {
				t.Fatal(err)
			}
			t.Run(fmt.Sprintf("%s-%02d", runner.label, i), func(t *testing.T) {
				conPTYProfile(t, t.TempDir())
				for _, profile := range []string{"cold", "warm"} {
					t.Logf("%s %s %.3f ms", runner.label, profile, run(t, dir))
				}
			})
		}
	}
}
