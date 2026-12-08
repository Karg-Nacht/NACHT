// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"context"
	"fmt"
	"math"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"nacht/internal/evidence"
)

var (
	dxgiCreate   = windows.NewLazySystemDLL("dxgi.dll").NewProc("CreateDXGIFactory1")
	dxgiAdapter3 = windows.GUID{Data1: 0x645967a4, Data2: 0x1392, Data3: 0x4310, Data4: [8]byte{0xa7, 0x98, 0x80, 0x53, 0xce, 0x3e, 0x93, 0xfd}}
	dxgiFactory1 = windows.GUID{Data1: 0x770aae78, Data2: 0xf26f, Data3: 0x4dba, Data4: [8]byte{0xa8, 0x29, 0x25, 0x3c, 0x83, 0xd1, 0xb3, 0x87}}
	wddmPDH      = windows.NewLazySystemDLL("pdh.dll")
)

type nativeCOMInterface struct{ table *[16]uintptr }

func (o *nativeCOMInterface) release() { syscall.SyscallN(o.table[2], uintptr(unsafe.Pointer(o))) }

type dxgiDescription struct {
	Name                                          [128]uint16
	Vendor, Device, Subsystem, Revision           uint32
	DedicatedVideo, DedicatedSystem, SharedSystem uintptr
	LUIDLow                                       uint32
	LUIDHigh                                      int32
	Flags                                         uint32
}

func graphicsLUID(high, low uint32) string { return fmt.Sprintf("%08x:%08x", high, low) }

func collectDXGI(ctx context.Context, _ *App) ([]evidence.DiagnosticRow, error) {
	if err := dxgiCreate.Find(); err != nil {
		return nil, evidence.SourceAbsent
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var factory *nativeCOMInterface
	result, _, _ := dxgiCreate.Call(uintptr(unsafe.Pointer(&dxgiFactory1)), uintptr(unsafe.Pointer(&factory)))
	if int32(result) < 0 {
		return nil, oleStatus(result)
	}
	if factory == nil {
		return nil, evidence.Malformed
	}
	defer factory.release()
	rows := []evidence.DiagnosticRow{}
	for i := 0; i < 64; i++ {
		if ctx.Err() != nil {
			return rows, ctx.Err()
		}
		var adapter *nativeCOMInterface
		result, _, _ := syscall.SyscallN(factory.table[12], uintptr(unsafe.Pointer(factory)), uintptr(i), uintptr(unsafe.Pointer(&adapter)))
		if uint32(result) == 0x887a0002 {
			return rows, nil
		}
		if int32(result) < 0 {
			return rows, oleStatus(result)
		}
		if adapter == nil {
			return rows, evidence.Malformed
		}
		var desc dxgiDescription
		result, _, _ = syscall.SyscallN(adapter.table[10], uintptr(unsafe.Pointer(adapter)), uintptr(unsafe.Pointer(&desc)))
		if int32(result) < 0 {
			adapter.release()
			return rows, oleStatus(result)
		}
		row := factRow(graphicsLUID(uint32(desc.LUIDHigh), desc.LUIDLow))
		fact(row, "description", windows.UTF16ToString(desc.Name[:]))
		fact(row, "vendor_id", fmt.Sprintf("%04x", desc.Vendor))
		fact(row, "device_id", fmt.Sprintf("%04x", desc.Device))
		fact(row, "dedicated_video_bytes", desc.DedicatedVideo)
		fact(row, "dedicated_system_bytes", desc.DedicatedSystem)
		fact(row, "shared_system_bytes", desc.SharedSystem)
		fact(row, "software_adapter", desc.Flags&2 != 0)
		fact(row, "subsystem_id", fmt.Sprintf("%08x", desc.Subsystem))
		fact(row, "revision_id", fmt.Sprintf("%02x", desc.Revision))
		if desc.Flags&2 == 0 {
			dxgiProcessMemory(adapter, row)
			collectKMTGraphics(desc, row)
		}
		adapter.release()
		rows = append(rows, row)
	}
	return rows, evidence.Budget
}

// QueryVideoMemoryInfo describes the calling process and node zero.
func dxgiProcessMemory(adapter *nativeCOMInterface, row evidence.DiagnosticRow) {
	var memoryAdapter *nativeCOMInterface
	status, _, _ := syscall.SyscallN(adapter.table[0], uintptr(unsafe.Pointer(adapter)),
		uintptr(unsafe.Pointer(&dxgiAdapter3)), uintptr(unsafe.Pointer(&memoryAdapter)))
	if int32(status) < 0 || memoryAdapter == nil {
		row.Missing["process_video_memory"] = evidence.Unsupported
		return
	}
	defer memoryAdapter.release()
	for segment, name := range []string{"local", "nonlocal"} {
		var memory [4]uint64
		result, _, _ := syscall.SyscallN(memoryAdapter.table[14], uintptr(unsafe.Pointer(memoryAdapter)),
			0, uintptr(segment), uintptr(unsafe.Pointer(&memory)))
		if int32(result) < 0 {
			row.Missing["process_node0_"+name+"_budget_bytes"] = windowsMissing(oleStatus(result))
			row.Missing["process_node0_"+name+"_usage_bytes"] = windowsMissing(oleStatus(result))
			continue
		}
		fact(row, "process_node0_"+name+"_budget_bytes", memory[0])
		fact(row, "process_node0_"+name+"_usage_bytes", memory[1])
	}
}

type pdhEngineValue struct {
	Name   *uint16
	Status uint32
	Value  float64
}

func engineIdentity(instance string) (string, string, string, bool) {
	pieces := strings.SplitN(instance, "_", 11)
	if len(pieces) != 11 || pieces[0] != "pid" || pieces[2] != "luid" ||
		pieces[5] != "phys" || pieces[7] != "eng" || pieces[9] != "engtype" {
		return "", "", "", false
	}
	high, hErr := strconv.ParseUint(strings.TrimPrefix(strings.ToLower(pieces[3]), "0x"), 16, 32)
	low, lErr := strconv.ParseUint(strings.TrimPrefix(strings.ToLower(pieces[4]), "0x"), 16, 32)
	pid, pidErr := strconv.ParseUint(pieces[1], 10, 32)
	node, nodeErr := strconv.ParseUint(pieces[6], 10, 32)
	engine, engineErr := strconv.ParseUint(pieces[8], 10, 32)
	if hErr != nil || lErr != nil || pidErr != nil || nodeErr != nil || engineErr != nil {
		return "", "", "", false
	}
	return graphicsLUID(uint32(high), uint32(low)), fmt.Sprintf("%d:%d:%d", pid, node, engine), pieces[10], true
}

func collectWDDM(ctx context.Context, _ *App) ([]evidence.DiagnosticRow, error) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		return nil, evidence.Unsupported
	}
	open := wddmPDH.NewProc("PdhOpenQueryW")
	add := wddmPDH.NewProc("PdhAddEnglishCounterW")
	collect := wddmPDH.NewProc("PdhCollectQueryData")
	array := wddmPDH.NewProc("PdhGetFormattedCounterArrayW")
	if err := add.Find(); err != nil {
		return nil, evidence.SourceAbsent
	}
	var query, counter uintptr
	status, _, _ := open.Call(0, 0, uintptr(unsafe.Pointer(&query)))
	if status != 0 {
		return nil, pdhIssue(status)
	}
	defer wddmPDH.NewProc("PdhCloseQuery").Call(query)
	name := windows.StringToUTF16Ptr(`\GPU Engine(*)\Utilization Percentage`)
	status, _, _ = add.Call(query, uintptr(unsafe.Pointer(name)), 0, uintptr(unsafe.Pointer(&counter)))
	if status != 0 {
		return nil, pdhIssue(status)
	}
	memory := [2]uintptr{}
	for i, field := range []string{"Dedicated Usage", "Shared Usage"} {
		name := windows.StringToUTF16Ptr("\\GPU Adapter Memory(*)\\" + field)
		status, _, _ = add.Call(query, uintptr(unsafe.Pointer(name)), 0, uintptr(unsafe.Pointer(&memory[i])))
		if status != 0 {
			memory[i] = 0
		}
	}
	status, _, _ = collect.Call(query)
	if status != 0 {
		return nil, pdhIssue(status)
	}
	warmup := factRow("sampling")
	fact(warmup, "stage", "warm_up")
	warmup.Missing["engine_utilization_percent"] = evidence.WindowInsufficient
	publishDiagnostic(ctx, []evidence.DiagnosticRow{warmup})
	start := time.Now()
	timer := time.NewTimer(250 * time.Millisecond)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return []evidence.DiagnosticRow{warmup}, ctx.Err()
	case <-timer.C:
	}
	status, _, _ = collect.Call(query)
	if status != 0 {
		return []evidence.DiagnosticRow{warmup}, pdhIssue(status)
	}
	window := time.Since(start)
	memoryRows := wddmMemoryRows(array, memory)
	publishDiagnostic(ctx, append([]evidence.DiagnosticRow{warmup}, memoryRows...))
	var size, count uint32
	const double = 0x200
	status, _, _ = array.Call(counter, double, uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&count)), 0)
	if uint32(status) != 0x800007d2 {
		return append([]evidence.DiagnosticRow{warmup}, memoryRows...), pdhIssue(status)
	}
	if size < 24 || size > 1<<20 {
		return append([]evidence.DiagnosticRow{warmup}, memoryRows...), evidence.Malformed
	}
	buf := make([]byte, size)
	status, _, _ = array.Call(counter, double, uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&count)), uintptr(unsafe.Pointer(&buf[0])))
	if status != 0 {
		return []evidence.DiagnosticRow{warmup}, pdhIssue(status)
	}
	if int(size) > len(buf) || int(count) > int(size)/int(unsafe.Sizeof(pdhEngineValue{})) {
		return nil, evidence.Malformed
	}
	pairs := unsafe.Slice((*pdhEngineValue)(unsafe.Pointer(&buf[0])), int(count))
	rows := memoryRows
	seen := map[string]bool{}
	unrecognized := 0
	for _, pair := range pairs {
		title := boundedWidePointer(buf, pair.Name)
		luid, instance, kind, ok := engineIdentity(title)
		if !ok {
			unrecognized++
			continue
		}
		id := luid + "/" + instance
		if seen[id] {
			continue
		}
		seen[id] = true
		if len(rows) == 512 {
			return rows, evidence.Budget
		}
		row := factRow(id)
		fact(row, "adapter_luid", luid)
		fact(row, "engine_type", kind)
		fact(row, "sample_window_ms", window.Milliseconds())
		if pair.Status > 1 || math.IsNaN(pair.Value) || math.IsInf(pair.Value, 0) || pair.Value < 0 {
			row.Missing["engine_utilization_percent"] = evidence.WindowInsufficient
		} else {
			fact(row, "engine_utilization_percent", strconv.FormatFloat(pair.Value, 'f', 3, 64))
		}
		rows = append(rows, row)
	}
	runtime.KeepAlive(buf)
	if len(rows) == 0 {
		return []evidence.DiagnosticRow{warmup}, evidence.WindowInsufficient
	}
	if unrecognized > 0 {
		row := factRow("unassociated-engine-instances")
		fact(row, "count", unrecognized)
		row.Missing["adapter_luid"] = evidence.Malformed
		rows = append(rows, row)
	}
	return rows, nil
}

type pdhLargeValue struct {
	name   *uint16
	status uint32
	value  int64
}

func wddmMemoryIdentity(instance string) (string, bool) {
	parts := strings.Split(instance, "_")
	if len(parts) != 5 || parts[0] != "luid" || parts[3] != "phys" || parts[4] != "0" {
		return "", false
	}
	high, h := strconv.ParseUint(strings.TrimPrefix(strings.ToLower(parts[1]), "0x"), 16, 32)
	low, l := strconv.ParseUint(strings.TrimPrefix(strings.ToLower(parts[2]), "0x"), 16, 32)
	return graphicsLUID(uint32(high), uint32(low)), h == nil && l == nil
}

func wddmMemoryRows(array *windows.LazyProc, counters [2]uintptr) []evidence.DiagnosticRow {
	var rows []evidence.DiagnosticRow
	for i, field := range []string{"adapter_dedicated_usage_bytes", "adapter_shared_usage_bytes"} {
		row := factRow(field)
		issue := evidence.Unsupported
		if counters[i] != 0 {
			memory, reason := wddmMemoryCounter(array, counters[i], field)
			rows = append(rows, memory...)
			issue = reason
		}
		if issue.Valid() {
			row.Missing[field] = issue
			rows = append(rows, row)
		}
	}
	return rows
}

func wddmMemoryCounter(array *windows.LazyProc, counter uintptr, field string) ([]evidence.DiagnosticRow, evidence.Reason) {
	const fmtLarge = 0x400
	var size, count uint32
	pairSize := uint32(unsafe.Sizeof(pdhLargeValue{}))
	status, _, _ := array.Call(counter, fmtLarge, uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&count)), 0)
	if uint32(status) != 0x800007d2 || size < pairSize || size > 1<<18 {
		return nil, evidence.WindowInsufficient
	}
	buf := make([]byte, size)
	status, _, _ = array.Call(counter, fmtLarge, uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&count)), uintptr(unsafe.Pointer(&buf[0])))
	if status != 0 || uint32(len(buf)) < size || count > size/pairSize {
		return nil, evidence.Malformed
	}
	pairs := unsafe.Slice((*pdhLargeValue)(unsafe.Pointer(&buf[0])), count)
	found := map[string]evidence.DiagnosticRow{}
	var rows []evidence.DiagnosticRow
	for _, pair := range pairs {
		luid, ok := wddmMemoryIdentity(boundedWidePointer(buf, pair.name))
		if !ok {
			continue
		}
		if old, duplicate := found[luid]; duplicate {
			delete(old.Values, field)
			old.Missing[field] = evidence.Malformed
			continue
		}
		row := factRow(luid + "/" + field)
		fact(row, "adapter_luid", luid)
		fact(row, "kind", "adapter_memory_node0")
		if pair.status <= 1 && pair.value >= 0 {
			fact(row, field, pair.value)
		} else {
			row.Missing[field] = evidence.WindowInsufficient
		}
		found[luid] = row
		rows = append(rows, row)
		if len(rows) == 64 {
			return rows, evidence.Budget
		}
	}
	runtime.KeepAlive(buf)
	return rows, ""
}

func boundedWidePointer(buf []byte, ptr *uint16) string {
	begin, address := uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(ptr))
	if address < begin || address-begin >= uintptr(len(buf)) || (address-begin)%2 != 0 {
		return ""
	}
	words := unsafe.Slice(ptr, (len(buf)-int(address-begin))/2)
	for i, word := range words {
		if word == 0 {
			return windows.UTF16ToString(words[:i])
		}
		if i >= 512 {
			break
		}
	}
	return ""
}

func pdhIssue(code uintptr) error {
	switch uint32(code) {
	case 0xc0000bb8, 0xc0000bb9:
		return errorsWithCode(evidence.Unsupported, "pdh", code)
	case 0x800007d5, 0xc0000bc6:
		return errorsWithCode(evidence.WindowInsufficient, "pdh", code)
	default:
		return errorsWithCode(evidence.Transient, "pdh", code)
	}
}
