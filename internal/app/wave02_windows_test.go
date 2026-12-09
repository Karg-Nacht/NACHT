// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"nacht/internal/config"
	"nacht/internal/core"
	"nacht/internal/evidence"
	"nacht/internal/processes"
	"nacht/internal/scan"
)

const security4688Fixture = `<Event xmlns="http://schemas.microsoft.com/win/2004/08/events/event"><System>
<Provider Name="Microsoft-Windows-Security-Auditing" Guid="{54849625-5478-4994-A5BA-3E3B0328C30D}"/>
<EventID>4688</EventID><Version>2</Version><Level>0</Level><Opcode>0</Opcode><Task>13312</Task>
<Keywords>0x8020000000000000</Keywords><TimeCreated SystemTime="2026-12-05T05:30:02.7012123Z"/>
<EventRecordID>42</EventRecordID><Execution ProcessID="4" ThreadID="100"/>
<Channel>Security</Channel><Computer>FIXTURE-HOST</Computer></System>
<EventData><Data Name="NewProcessId">0xfa0</Data><Data Name="ProcessId">0xbbb</Data>
<Data Name="SubjectUserName">secret-fixture-user</Data><Data Name="CommandLine">secret-fixture-command</Data></EventData></Event>`

func TestWave02EventNormalization(t *testing.T) {
	event, err := normalizeEvent(security4688Fixture, "Security", "fixture-host", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if event.RecordID != 42 || event.ID != 4688 || !event.LocalOrigin || event.Created.Location() != time.UTC ||
		event.Interpretation != "process_created" || event.Data["NewProcessId"] != 4000 || *event.ExecutionPID != 4 ||
		event.UninterpretedFields != 3 {
		t.Fatalf("unexpected normalized event: %+v", event)
	}
	raw, _ := json.Marshal(event)
	for _, forbidden := range []string{"secret-fixture", "FIXTURE-HOST", "CommandLine", "SubjectUserName"} {
		if strings.Contains(string(raw), forbidden) {
			t.Fatalf("unexpected persisted field %q", forbidden)
		}
	}
	repeated, _ := normalizeEvent(security4688Fixture, "Security", "fixture-host", time.Now().Add(time.Hour))
	reused, _ := normalizeEvent(strings.Replace(security4688Fixture, "05:30:02.", "05:31:02.", 1), "Security", "fixture-host", time.Now())
	distinct, _ := normalizeEvent(strings.Replace(security4688Fixture, ">42<", ">43<", 1), "Security", "fixture-host", time.Now())
	if event.Identity != repeated.Identity || event.Identity == reused.Identity || event.Identity == distinct.Identity {
		t.Fatal("overlap, log replacement or simultaneous event identity is wrong")
	}
	var retained []evidence.EventRecord
	seen := map[string]bool{}
	if !retainEvent(&retained, seen, event) || retainEvent(&retained, seen, repeated) ||
		!retainEvent(&retained, seen, reused) || !retainEvent(&retained, seen, distinct) || len(retained) != 3 {
		t.Fatalf("deduplication lost a distinct event: %+v", retained)
	}
	kernelFixture := strings.NewReplacer(
		"Microsoft-Windows-Security-Auditing", "Microsoft-Windows-Kernel-Power",
		"{54849625-5478-4994-A5BA-3E3B0328C30D}", "{331C3B3A-2005-44C2-AC5E-77220C37D6B4}",
		">4688<", ">41<", "<Channel>Security", "<Channel>System", "NewProcessId", "BugcheckCode", "0xfa0", "159",
	).Replace(security4688Fixture)
	kernel, err := normalizeEvent(kernelFixture, "System", "fixture-host", time.Now())
	if err != nil || kernel.Interpretation != "unclean_restart_reported" || kernel.Data["BugcheckCode"] != 159 {
		t.Fatalf("Kernel-Power fixture failed: %+v %v", kernel, err)
	}
	unknown, err := normalizeEvent(strings.Replace(security4688Fixture, ">2<", ">9<", 1), "Security", "fixture-host", time.Now())
	if err != nil || unknown.Interpretation != "" || len(unknown.Data) != 0 {
		t.Fatalf("unknown schema was interpreted: %+v %v", unknown, err)
	}
	duplicate := strings.Replace(security4688Fixture, "</EventData>", "<Data Name=\"NewProcessId\">0xae</Data></EventData>", 1)
	conflict, err := normalizeEvent(duplicate, "Security", "fixture-host", time.Now())
	if err != nil || len(conflict.Data) != 0 {
		t.Fatalf("duplicate subject is ambiguous: %+v %v", conflict, err)
	}
	if _, err := normalizeEvent(security4688Fixture, "System", "fixture-host", time.Now()); err == nil {
		t.Fatal("accepted conflicting channel")
	}
	if _, err := normalizeEvent("<Event><malformed>", "Security", "fixture-host", time.Now()); err == nil {
		t.Fatal("accepted malformed XML")
	}
}

func TestWave02NativeEventCollection(t *testing.T) {
	p, _ := eventProfileByName("quick")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	batch, err := collectEventLog(ctx, p, func(evidence.EventBatch) {})
	if len(batch.Channels) != 3 || !batch.DiscoveryComplete || batch.DiscoveredTotal < 3 {
		t.Fatalf("channel discovery failed: %+v %v", batch.Channels, err)
	}
	for i, c := range batch.Channels {
		if i < 2 && (!c.Queried || c.Enabled == nil || !*c.Enabled || c.Accessible == nil || !*c.Accessible) {
			t.Fatalf("channel not read: %+v", c)
		}
		t.Logf("%s count=%d queried=%v complete=%v truncated=%v malformed=%d reason=%s native=%v",
			c.Channel, c.Count, c.Queried, c.Complete, c.Truncated, c.Malformed, c.Reason, c.Native)
	}
	if c := batch.Channels[2]; c.Accessible != nil && !*c.Accessible &&
		(c.Reason != evidence.Restricted || c.Native == nil || c.Native.Code != 5) {
		t.Fatalf("Security channel denial lost: %+v", c)
	}
}

func TestWave02NativeEventPartialAndHandles(t *testing.T) {
	const child = "NACHT_EVENT_HANDLE_TEST_CHILD"
	if os.Getenv(child) != "1" {
		// Other providers and the Go scheduler open process-wide handles.
		// Run the native sample in a fresh test process with only this workload.
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		exe, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.CommandContext(ctx, exe, "-test.run=^TestWave02NativeEventPartialAndHandles$", "-test.v")
		cmd.Env = append(os.Environ(), child+"=1", "GOMAXPROCS=2")
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("isolated native handle test: %v\n%s", err, output)
		}
		t.Logf("%s", output)
		return
	}
	proc := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetProcessHandleCount")
	count := func() uint32 {
		var n uint32
		ok, _, err := proc.Call(uintptr(windows.CurrentProcess()), uintptr(unsafe.Pointer(&n)))
		if ok == 0 {
			t.Fatal(err)
		}
		return n
	}
	p := eventProfile{"fixture", 7 * 24 * time.Hour, 1}
	// Use a single native owner thread and exercise the same path before
	// measuring. The Go scheduler also holds Windows handles for its threads.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	collect := func() {
		ctx, cancel := context.WithCancel(context.Background())
		batch, err := collectEventLog(ctx, p, func(b evidence.EventBatch) {
			if len(b.Records) != 0 {
				cancel()
			}
		})
		cancel()
		if len(batch.Records) == 0 {
			t.Fatal("fixture requires one local System event in the last seven days")
		}
		if batch.Channels[0].Count != 1 || !batch.Channels[0].Truncated ||
			!errors.Is(err, evidence.Canceled) || batch.Channels[1].Reason != evidence.Canceled {
			t.Fatalf("partial results or cap lost: %+v, %v", batch.Channels, err)
		}
	}
	for i := 0; i < 32; i++ {
		collect()
	}
	// A Go thread can appear in ThreadCreateProfile before its Windows
	// handles have been opened. Sample both counters while no provider runs.
	snapshot := func() (uint32, int) {
		runtime.GC()
		handles := count()
		threads, _ := runtime.ThreadCreateProfile(nil)
		quietSince := time.Now()
		for deadline := quietSince.Add(time.Second); time.Now().Before(deadline); {
			time.Sleep(10 * time.Millisecond)
			nextHandles := count()
			nextThreads, _ := runtime.ThreadCreateProfile(nil)
			if nextHandles != handles || nextThreads != threads {
				handles, threads, quietSince = nextHandles, nextThreads, time.Now()
			} else if time.Since(quietSince) >= 100*time.Millisecond {
				return handles, threads
			}
		}
		t.Fatal("process handle and thread counters did not settle while idle")
		return 0, 0
	}
	initial, threads := snapshot()
	stableEpochs := 0
	for epoch := 0; epoch < 12 && stableEpochs < 3; epoch++ {
		for i := 0; i < 32; i++ {
			collect()
		}
		after, currentThreads := snapshot()
		t.Logf("native query stress epoch %d: handles %d -> %d, runtime threads %d -> %d",
			epoch+1, initial, after, threads, currentThreads)
		if currentThreads != threads {
			// A new Go runtime thread owns Windows handles for its lifetime.
			// Require three consecutive comparable epochs under the same limit.
			initial, threads, stableEpochs = after, currentThreads, 0
			continue
		}
		if after > initial+4 {
			t.Fatalf("handle count grew from %d to %d", initial, after)
		}
		stableEpochs++
	}
	if stableEpochs != 3 {
		t.Fatal("could not establish a stable runtime thread population")
	}
	expired, stop := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer stop()
	timed, _ := collectEventLog(expired, p, func(evidence.EventBatch) {})
	for _, channel := range timed.Channels {
		if channel.Reason != evidence.Timeout || channel.Queried {
			t.Fatalf("expired query claimed data: %+v", channel)
		}
	}
	enabled := false
	state := evidence.EventChannel{Channel: "disabled-fixture", Enabled: &enabled}
	queryEvents(context.Background(), nil, evidence.EventWindow{}, &state, "", nil, nil)
	if state.Reason != evidence.Disabled || state.Queried {
		t.Fatalf("disabled channel incorrectly read: %+v", state)
	}
	state = evidence.EventChannel{Channel: "NACHT-NoSuchChannel-Fixture"}
	queryEvents(context.Background(), windows.StringToUTF16Ptr(state.Channel), evidence.EventWindow{Start: time.Now().Add(-time.Hour), End: time.Now()}, &state, "", nil, nil)
	if state.Reason != evidence.SourceAbsent || state.Queried {
		t.Fatalf("missing channel incorrectly read: %+v", state)
	}
}

func TestWave02EndpointLayouts(t *testing.T) {
	const ticks = 134095680000000000
	for _, fixture := range []struct {
		protocol                                  string
		family                                    uint32
		pidOffset, timeOffset, stride, portOffset int
	}{
		{"tcp", windows.AF_INET, 20, 24, 160, 8},
		{"tcp", windows.AF_INET6, 52, 56, 192, 20},
		{"udp", windows.AF_INET, 8, 16, 160, 4},
		{"udp", windows.AF_INET6, 24, 32, 176, 20},
	} {
		t.Run(fmt.Sprint(fixture.protocol, fixture.family), func(t *testing.T) {
			table := make([]byte, 8+fixture.stride)
			binary.LittleEndian.PutUint32(table[:4], 1)
			row := table[8:]
			binary.LittleEndian.PutUint32(row[fixture.pidOffset:], 4000)
			binary.LittleEndian.PutUint64(row[fixture.timeOffset:], ticks)
			binary.BigEndian.PutUint16(row[fixture.portOffset:], 12345)
			rows, err := decodeEndpoints(table, fixture.protocol, fixture.family, true)
			if err != nil || len(rows) != 1 || rows[0].Pid != 4000 || rows[0].BoundAt == nil || !strings.HasSuffix(rows[0].Local, ":12345") {
				t.Fatalf("%+v %v", rows, err)
			}
			if _, err := decodeEndpoints(table[:len(table)-1], fixture.protocol, fixture.family, true); err == nil {
				t.Fatal("accepted a partial native row")
			}
		})
	}
}

func TestWave02NativeProcessAndEndpoints(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pid := uint32(os.Getpid())
	boot, err := processes.BootIdentifier()
	if err != nil {
		t.Fatal(err)
	}
	first := processes.ObserveIdentity(ctx, pid, boot)
	second := processes.ObserveIdentity(ctx, pid, boot)
	if first.Identity == nil || second.Identity == nil || *first.Identity != *second.Identity {
		t.Fatalf("current process identity changed: %+v %+v", first, second)
	}
	image, parent, id := processes.InspectExecutable(ctx, pid, first.Identity.Created, boot)
	if image == "" || parent == nil || id == nil || *id != *first.Identity {
		t.Fatalf("same-handle executable metadata missing (image present=%v, parent present=%v)", image != "", parent != nil)
	}
	if path, _, id := processes.InspectExecutable(ctx, pid, first.Identity.Created.Add(-time.Second), boot); path != "" || id != nil {
		t.Fatal("mismatched creation time attached executable metadata")
	}
	type socket struct {
		protocol, address string
	}
	var sockets []socket
	for _, fixture := range []struct{ network, address string }{
		{"tcp4", "127.0.0.1:0"}, {"tcp6", "[::1]:0"}, {"udp4", "127.0.0.1:0"}, {"udp6", "[::1]:0"},
	} {
		var addr net.Addr
		if strings.HasPrefix(fixture.network, "tcp") {
			l, err := net.Listen(fixture.network, fixture.address)
			if errors.Is(err, windows.WSAEAFNOSUPPORT) || errors.Is(err, windows.WSAEADDRNOTAVAIL) {
				t.Logf("%s is unavailable on this host", fixture.network)
				continue
			}
			if err != nil {
				t.Fatal(err)
			}
			defer l.Close()
			addr = l.Addr()
		} else {
			l, err := net.ListenPacket(fixture.network, fixture.address)
			if errors.Is(err, windows.WSAEAFNOSUPPORT) || errors.Is(err, windows.WSAEADDRNOTAVAIL) {
				t.Logf("%s is unavailable on this host", fixture.network)
				continue
			}
			if err != nil {
				t.Fatal(err)
			}
			defer l.Close()
			addr = l.LocalAddr()
		}
		sockets = append(sockets, socket{fixture.network, addr.String()})
	}
	data := collectAttributedEndpointsWithCheckpoint(ctx, nil)
	for _, s := range sockets {
		found := false
		for i, row := range data.rows {
			if row.Local != s.address || row.Protocol != s.protocol[:3] || row.Pid != int32(pid) {
				continue
			}
			found = true
			o := data.windows.Rows[i]
			if o.Status == evidence.Linked && o.Process != nil && o.Process.ID == first.Identity.ID {
				t.Logf("%s native timestamp and process owner verified", s.protocol)
			} else if o.BoundAt == nil && o.Status == evidence.Unresolved {
				t.Logf("%s supplied PID only with this token, unresolved (%s)", s.protocol, o.Reason)
			} else {
				t.Fatalf("untrustworthy %s ownership: %+v", s.protocol, o)
			}
		}
		if !found {
			truncated := false
			for _, o := range data.fields {
				truncated = truncated || o.Scope == s.protocol && o.State == evidence.Incomplete
			}
			if !truncated {
				t.Fatalf("%s socket missing from native endpoint table: %v", s.protocol, data.err)
			}
			t.Logf("%s fixture fell outside the endpoint count cap", s.protocol)
		}
	}
}

func TestWave02MeasureTrustLanes(t *testing.T) {
	if os.Getenv("NACHT_MEASURE_TRUST") != "1" {
		t.Skip("opt-in same-host file-inspection timing")
	}
	type total struct {
		Count               int
		WaitMS, ExecutionMS time.Duration
	}
	events := make(chan core.NativeTiming, 4096)
	lane := map[core.NativeFamily]string{core.NativeTrust: "other_file_inspection", core.NativeServiceTrust: "service_file_inspection"}
	ctx := core.WithNativeTimings(context.Background(), func(s core.NativeTiming) {
		if lane[s.Family] != "" {
			select {
			case events <- s:
			default:
			}
		}
	})
	for sample := 0; sample < 5; sample++ {
		app := New(config.Defaults(), "wave02-measure", nil)
		_, err := app.RunScan(ctx, scan.Request{Profile: scan.Security}, nil)
		if err != nil {
			t.Fatal(err)
		}
		stats := map[string]total{}
		for len(events) > 0 {
			s := <-events
			name := lane[s.Family]
			v := stats[name]
			v.Count++
			v.WaitMS += s.Wait
			v.ExecutionMS += s.Execution
			stats[name] = v
		}
		for name, v := range stats {
			t.Logf("sample %d %s operations=%d queue_ms=%.2f execution_ms=%.2f",
				sample+1, name, v.Count, float64(v.WaitMS)/float64(time.Millisecond), float64(v.ExecutionMS)/float64(time.Millisecond))
		}
	}
}

func TestWave02LegacyEventTransportEquivalence(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	end := time.Now().UTC().Truncate(time.Second)
	window := evidence.EventWindow{Start: end.Add(-7 * 24 * time.Hour), End: end, Scope: legacyEventScope}
	native := collectEventSummary(ctx, ctx, window, func([]eventHeader, error) {})
	wrapper := scanEventsUtility(ctx, window)
	if native.Error != "" || wrapper.Error != "" {
		t.Fatalf("provider error: native=%q, utility=%q", native.Error, wrapper.Error)
	}
	normalize := func(result scan.Result) map[string]int {
		keys := map[string]int{}
		events, ok := result.Data.([]eventHeader)
		if !ok {
			t.Fatalf("changed legacy record shape: %T", result.Data)
		}
		for _, record := range events {
			at, err := time.Parse(time.RFC3339Nano, record.System.TimeCreated.Time)
			if err != nil {
				t.Fatal(err)
			}
			key := fmt.Sprintf("%s/%s/%d/%d/%s", record.System.Channel, record.System.Provider.Name,
				record.System.EventID, record.System.Level, at.UTC().Format(time.RFC3339Nano))
			keys[key]++
		}
		return keys
	}
	nativeKeys, wrapperKeys := normalize(native), normalize(wrapper)
	if !maps.Equal(nativeKeys, wrapperKeys) {
		t.Fatalf("same-window projection differs (native %d distinct, wrapper %d distinct)", len(nativeKeys), len(wrapperKeys))
	}
	t.Logf("%d distinct errors in the identical fixed window matched both transports", len(nativeKeys))
}

func TestWave02ProcessExitFixture(t *testing.T) {
	if os.Getenv("NACHT_TEST_PROCESS_FIXTURE") != "1" {
		return
	}
	fmt.Println("ready")
	_, _ = io.Copy(io.Discard, os.Stdin)
}

func TestWave02NativeProcessExitAndEndpointDisappearance(t *testing.T) {
	ctx := context.Background()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	boot, err := processes.BootIdentifier()
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 8; i++ {
		child := exec.Command(executable, "-test.run=^TestWave02ProcessExitFixture$")
		child.Env = append(os.Environ(), "NACHT_TEST_PROCESS_FIXTURE=1")
		in, err := child.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		out, err := child.StdoutPipe()
		if err != nil {
			_ = in.Close()
			t.Fatal(err)
		}
		if err := child.Start(); err != nil {
			_ = in.Close()
			_ = out.Close()
			t.Fatal(err)
		}
		line, readErr := bufio.NewReader(out).ReadString('\n')
		pid := uint32(child.Process.Pid)
		live := processes.ObserveIdentity(ctx, pid, boot)
		_ = in.Close()
		waitErr := child.Wait()
		if readErr != nil || strings.TrimSpace(line) != "ready" || waitErr != nil || live.Identity == nil {
			t.Fatalf("fixture handshake or process observation failed: read=%v wait=%v observed=%+v", readErr, waitErr, live)
		}
		after := processes.ObserveIdentity(ctx, pid, boot)
		if after.Identity != nil && *after.Identity == *live.Identity {
			t.Fatal("an exited instance still claims a live identity")
		}
	}
	conn, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := conn.LocalAddr().String()
	present := func(data endpointInventory) bool {
		for _, row := range data.rows {
			if row.Protocol == "udp" && row.Local == address && row.Pid == int32(os.Getpid()) {
				return true
			}
		}
		return false
	}
	before := collectAttributedEndpointsWithCheckpoint(ctx, nil)
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	after := collectAttributedEndpointsWithCheckpoint(ctx, nil)
	if !present(before) || present(after) {
		t.Fatal("disappearing endpoint was not captured as distinct observations")
	}
}
