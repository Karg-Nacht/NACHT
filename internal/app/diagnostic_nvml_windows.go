// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"bytes"
	"context"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"nacht/internal/evidence"
)

type nvmlRuntime windows.Handle

func (lib nvmlRuntime) proc(name string) uintptr {
	value, _ := windows.GetProcAddress(windows.Handle(lib), name)
	return value
}

func nvmlStatus(status uintptr) evidence.Reason {
	switch uint32(status) {
	case 0:
		return ""
	case 3, 13, 18, 25:
		return evidence.Unsupported
	case 4:
		return evidence.Restricted
	case 6, 15, 28:
		return evidence.ObjectAbsent
	case 9, 12:
		return evidence.SourceAbsent
	case 10:
		return evidence.Timeout
	default:
		return evidence.Transient
	}
}

func nvmlQuery(ctx context.Context, address uintptr, args []uintptr, out unsafe.Pointer) evidence.Reason {
	if err := ctx.Err(); err != nil {
		return evidence.FromError(err)
	}
	if address == 0 {
		return evidence.Unsupported
	}
	// Convert the output pointer in the syscall argument so Go keeps its
	// storage valid across the native call.
	var status uintptr
	switch len(args) {
	case 0:
		status, _, _ = syscall.SyscallN(address, uintptr(out))
	case 1:
		status, _, _ = syscall.SyscallN(address, args[0], uintptr(out))
	case 2:
		status, _, _ = syscall.SyscallN(address, args[0], args[1], uintptr(out))
	default:
		return evidence.Malformed
	}
	return nvmlStatus(status)
}

func nvmlText(ctx context.Context, lib nvmlRuntime, name string, args ...uintptr) (string, evidence.Reason) {
	var data [96]byte
	if ctx.Err() != nil {
		return "", evidence.FromError(ctx.Err())
	}
	address := lib.proc(name)
	if address == 0 {
		return "", evidence.Unsupported
	}
	var status uintptr
	switch len(args) {
	case 0:
		status, _, _ = syscall.SyscallN(address, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)))
	case 1:
		status, _, _ = syscall.SyscallN(address, args[0], uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)))
	default:
		return "", evidence.Malformed
	}
	if issue := nvmlStatus(status); issue.Valid() {
		return "", issue
	}
	end := bytes.IndexByte(data[:], 0)
	if end < 1 {
		return "", evidence.Malformed
	}
	return string(data[:end]), ""
}

func collectNVML(ctx context.Context, a *App) ([]evidence.DiagnosticRow, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !a.Settings.Monitoring.GPU.Enabled {
		return nil, evidence.Disabled
	}
	if runtime.GOARCH != "amd64" {
		return nil, evidence.Unsupported
	}
	dir, err := windows.GetSystemDirectory()
	if err != nil {
		return nil, err
	}
	handle, err := windows.LoadLibraryEx(filepath.Join(dir, "nvml.dll"), 0, windows.LOAD_LIBRARY_SEARCH_SYSTEM32)
	if err != nil {
		switch err {
		case windows.ERROR_MOD_NOT_FOUND, windows.ERROR_FILE_NOT_FOUND:
			return nil, evidence.SourceAbsent
		case windows.ERROR_BAD_EXE_FORMAT:
			return nil, evidence.Unsupported
		default:
			return nil, err
		}
	}
	defer windows.FreeLibrary(handle)
	lib := nvmlRuntime(handle)
	init, shutdown := lib.proc("nvmlInit_v2"), lib.proc("nvmlShutdown")
	if init == 0 || shutdown == 0 {
		return nil, evidence.Unsupported
	}
	status, _, _ := syscall.SyscallN(init)
	if issue := nvmlStatus(status); issue.Valid() {
		return nil, issue
	}
	defer syscall.SyscallN(shutdown)

	var count uint32
	if issue := nvmlQuery(ctx, lib.proc("nvmlDeviceGetCount_v2"), nil, unsafe.Pointer(&count)); issue.Valid() {
		return nil, issue
	}
	if count == 0 {
		return nil, evidence.ObjectAbsent
	}
	version, _ := nvmlText(ctx, lib, "nvmlSystemGetNVMLVersion")
	driver, _ := nvmlText(ctx, lib, "nvmlSystemGetDriverVersion")
	var rows []evidence.DiagnosticRow
	seen := map[string]bool{}
	var incomplete evidence.Reason
	for i := uint32(0); i < min(count, 32); i++ {
		if ctx.Err() != nil {
			return rows, ctx.Err()
		}
		var device uintptr
		issue := nvmlQuery(ctx, lib.proc("nvmlDeviceGetHandleByIndex_v2"), []uintptr{uintptr(i)}, unsafe.Pointer(&device))
		if issue.Valid() {
			incomplete = issue
			continue
		}
		if device == 0 {
			incomplete = evidence.Malformed
			continue
		}
		uuid, issue := nvmlText(ctx, lib, "nvmlDeviceGetUUID", device)
		uuid = strings.ToLower(uuid)
		if issue.Valid() || !validNVIDIAUUID(uuid) || seen[uuid] {
			if !issue.Valid() {
				issue = evidence.Malformed
			}
			incomplete = issue
			continue
		}
		seen[uuid] = true
		row := nvmlDeviceFacts(ctx, lib, device, privateIdentity("nvidia-gpu", uuid))
		row.DeviceInstance = uuid // Kept in memory for matching the existing NVIDIA utility.
		textFact(row, "provider_version", version, evidence.Unknown)
		textFact(row, "driver_version", driver, evidence.Unknown)
		rows = append(rows, row)
		publishDiagnostic(ctx, rows)
	}
	if len(rows) > 0 && ctx.Err() == nil {
		identities := cudaGraphicsIdentities(ctx, dir)
		for _, row := range rows {
			if luid := identities[row.DeviceInstance]; luid != "" {
				fact(row, "adapter_luid", luid)
			} else {
				row.Missing["adapter_luid"] = evidence.Unknown
			}
		}
	}
	if count > 32 {
		return rows, evidence.Budget
	}
	if incomplete.Valid() {
		return rows, incomplete
	}
	return rows, nil
}

// CUDA is used only for the documented UUID-to-LUID mapping. No compute
// context is created. Multiple compute devices with a shared LUID are excluded.
func cudaGraphicsIdentities(ctx context.Context, systemDir string) map[string]string {
	driver, err := windows.LoadLibraryEx(filepath.Join(systemDir, "nvcuda.dll"), 0, windows.LOAD_LIBRARY_SEARCH_SYSTEM32)
	if err != nil {
		return nil
	}
	defer windows.FreeLibrary(driver)
	lib := nvmlRuntime(driver)
	init, countProc, get := lib.proc("cuInit"), lib.proc("cuDeviceGetCount"), lib.proc("cuDeviceGet")
	uuidProc, luidProc := lib.proc("cuDeviceGetUuid_v2"), lib.proc("cuDeviceGetLuid")
	if init == 0 || countProc == 0 || get == 0 || uuidProc == 0 || luidProc == 0 || ctx.Err() != nil {
		return nil
	}
	status, _, _ := syscall.SyscallN(init, 0)
	if status != 0 {
		return nil
	}
	var count int32
	status, _, _ = syscall.SyscallN(countProc, uintptr(unsafe.Pointer(&count)))
	if status != 0 || count < 1 || count > 32 {
		return nil
	}
	ids := make(map[string]string, count)
	owners := make(map[string]string, count)
	for i := int32(0); i < count && ctx.Err() == nil; i++ {
		var dev int32
		status, _, _ = syscall.SyscallN(get, uintptr(unsafe.Pointer(&dev)), uintptr(i))
		if status != 0 {
			continue
		}
		var uuid [16]byte
		status, _, _ = syscall.SyscallN(uuidProc, uintptr(unsafe.Pointer(&uuid)), uintptr(dev))
		if status != 0 || uuid == [16]byte{} {
			continue
		}
		var luid [2]uint32
		var mask uint32
		status, _, _ = syscall.SyscallN(luidProc, uintptr(unsafe.Pointer(&luid)), uintptr(unsafe.Pointer(&mask)), uintptr(dev))
		if status != 0 || luid == [2]uint32{} || mask != 1 {
			continue
		}
		id := fmt.Sprintf("gpu-%x-%x-%x-%x-%x", uuid[:4], uuid[4:6], uuid[6:8], uuid[8:10], uuid[10:])
		key := graphicsLUID(luid[1], luid[0])
		if previous, found := owners[key]; found {
			delete(ids, previous)
			continue
		}
		owners[key], ids[id] = id, key
	}
	return ids
}

func validNVIDIAUUID(value string) bool {
	if len(value) != 40 || !strings.HasPrefix(value, "gpu-") {
		return false
	}
	for i, char := range value[4:] {
		switch i {
		case 8, 13, 18, 23:
			if char != '-' {
				return false
			}
		default:
			if char < '0' || char > '9' {
				if char < 'a' || char > 'f' {
					return false
				}
			}
		}
	}
	return true
}

func nvmlDeviceFacts(ctx context.Context, lib nvmlRuntime, device uintptr, key string) evidence.DiagnosticRow {
	row := factRow(key)
	fact(row, "vendor_id", "10de")
	name, issue := nvmlText(ctx, lib, "nvmlDeviceGetName", device)
	if issue.Valid() {
		row.Missing["description"] = issue
	} else {
		textFact(row, "description", name, evidence.Unknown)
	}
	for _, spec := range []struct {
		api, field string
		extra      []uintptr
		max        uint32
		divisor    float64
	}{
		{"nvmlDeviceGetTemperature", "temperature_celsius", []uintptr{0}, 200, 1},
		{"nvmlDeviceGetPowerUsage", "power_watts", nil, 10000000, 1000},
		{"nvmlDeviceGetEnforcedPowerLimit", "enforced_power_limit_watts", nil, 10000000, 1000},
		{"nvmlDeviceGetClockInfo", "graphics_clock_mhz", []uintptr{0}, 100000, 1},
		{"nvmlDeviceGetClockInfo", "memory_clock_mhz", []uintptr{2}, 100000, 1},
		{"nvmlDeviceGetFanSpeed", "intended_fan_percent", nil, 1000, 1},
		{"nvmlDeviceGetPerformanceState", "performance_state", nil, 15, 1},
	} {
		var raw uint32
		issue := nvmlQuery(ctx, lib.proc(spec.api), append([]uintptr{device}, spec.extra...), unsafe.Pointer(&raw))
		switch {
		case issue.Valid():
			row.Missing[spec.field] = issue
		case raw > spec.max:
			row.Missing[spec.field] = evidence.Unknown
		default:
			fact(row, spec.field, float64(raw)/spec.divisor)
		}
	}
	var utilization [2]uint32
	if issue := nvmlQuery(ctx, lib.proc("nvmlDeviceGetUtilizationRates"), []uintptr{device}, unsafe.Pointer(&utilization)); issue.Valid() {
		row.Missing["gpu_busy_percent"] = issue
	} else if utilization[0] > 100 {
		row.Missing["gpu_busy_percent"] = evidence.Malformed
	} else {
		fact(row, "gpu_busy_percent", utilization[0])
	}
	var memory [3]uint64
	if issue := nvmlQuery(ctx, lib.proc("nvmlDeviceGetMemoryInfo"), []uintptr{device}, unsafe.Pointer(&memory)); issue.Valid() {
		row.Missing["framebuffer_used_bytes"] = issue
	} else if memory[0] == 0 || memory[1] > memory[0] || memory[2] > memory[0] {
		row.Missing["framebuffer_used_bytes"] = evidence.Malformed
	} else {
		fact(row, "framebuffer_total_bytes", memory[0])
		fact(row, "framebuffer_free_bytes", memory[1])
		fact(row, "framebuffer_used_bytes", memory[2])
	}
	var pci struct {
		legacyID                                    [16]byte
		segment, bus, device, deviceID, subsystemID uint32
		busID                                       [32]byte
	}
	if issue := nvmlQuery(ctx, lib.proc("nvmlDeviceGetPciInfo_v3"), []uintptr{device}, unsafe.Pointer(&pci)); issue.Valid() {
		row.Missing["pci_address"] = issue
	} else {
		if end := bytes.IndexByte(pci.busID[:], 0); end > 0 {
			fact(row, "pci_address", string(pci.busID[:end]))
		} else {
			row.Missing["pci_address"] = evidence.Malformed
		}
		fact(row, "device_id", fmt.Sprintf("%04x", pci.deviceID>>16))
		fact(row, "subsystem_id", fmt.Sprintf("%08x", pci.subsystemID))
	}
	return row
}
