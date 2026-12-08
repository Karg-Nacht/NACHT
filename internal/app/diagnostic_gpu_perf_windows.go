// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"fmt"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
	"nacht/internal/evidence"
)

const (
	kmtAdapterAddress  = 6
	kmtNodePerfData    = 61
	kmtAdapterPerfData = 62
	kmtAdapterPerfCaps = 63
)

var (
	displayGDI = windows.NewLazySystemDLL("gdi32.dll")
	kmtOpen    = displayGDI.NewProc("D3DKMTOpenAdapterFromLuid")
	kmtClose   = displayGDI.NewProc("D3DKMTCloseAdapter")
	kmtQuery   = displayGDI.NewProc("D3DKMTQueryAdapterInfo")
)

type kmtQueryInput struct {
	handle, kind uint32
	data         unsafe.Pointer
	size         uint32
}

type kmtAdapterPerformance struct {
	physicalIndex                                                        uint32
	memoryHz, maxMemoryHz, maxOCMemoryHz, memoryBandwidth, pcieBandwidth uint64
	fanRPM, powerTenthsPercent, temperatureTenthsC                       uint32
	powerStateOverride                                                   uint8
}

type kmtAdapterCaps struct {
	physicalIndex                                 uint32
	maxMemoryBandwidth, maxPCIeBandwidth          uint64
	maxFanRPM, temperatureMax, temperatureWarning uint32
}

type kmtNodePerformance struct {
	nodeOrdinal, physicalIndex                    uint32
	frequencyHz, maxFrequencyHz, maxOCFrequencyHz uint64
	voltage, maxVoltage, maxOCVoltage             uint32
	maxTransitionLatency, reserved                uint64
}

func kmtReason(status uintptr) evidence.Reason {
	switch uint32(status) {
	case 0:
		return ""
	case 0xc0000022:
		return evidence.Restricted
	case 0xc000000d, 0xc0000002, 0xc00000bb:
		return evidence.Unsupported
	case 0xc000009d:
		return evidence.ObjectAbsent
	default:
		return evidence.Transient
	}
}

func kmtRead[T any](handle, kind uint32, value *T) evidence.Reason {
	input := kmtQueryInput{handle: handle, kind: kind, data: unsafe.Pointer(value), size: uint32(unsafe.Sizeof(*value))}
	status, _, _ := kmtQuery.Call(uintptr(unsafe.Pointer(&input)))
	runtime.KeepAlive(value)
	return kmtReason(status)
}

func collectKMTGraphics(desc dxgiDescription, row evidence.DiagnosticRow) {
	if unsafe.Sizeof(uintptr(0)) != 8 || kmtOpen.Find() != nil || kmtClose.Find() != nil || kmtQuery.Find() != nil {
		row.Missing["wddm_performance"] = evidence.Unsupported
		return
	}
	native := [3]uint32{desc.LUIDLow, uint32(desc.LUIDHigh)}
	status, _, _ := kmtOpen.Call(uintptr(unsafe.Pointer(&native)))
	if issue := kmtReason(status); issue.Valid() {
		row.Missing["wddm_performance"] = issue
		return
	}
	handle := native[2]
	if handle == 0 {
		row.Missing["wddm_performance"] = evidence.Malformed
		return
	}
	defer kmtClose.Call(uintptr(unsafe.Pointer(&handle)))

	var address [3]uint32
	if issue := kmtRead(handle, kmtAdapterAddress, &address); !issue.Valid() &&
		address[0] <= 255 && address[1] <= 31 && address[2] <= 7 && address != [3]uint32{} {
		fact(row, "pci_bus_device_function", fmt.Sprintf("%02x:%02x.%x", address[0], address[1], address[2]))
	}

	var caps kmtAdapterCaps
	if issue := kmtRead(handle, kmtAdapterPerfCaps, &caps); issue.Valid() {
		caps = kmtAdapterCaps{}
	}
	var sample kmtAdapterPerformance
	if issue := kmtRead(handle, kmtAdapterPerfData, &sample); issue.Valid() {
		row.Missing["wddm_performance"] = issue
	} else {
		kmtPerformanceFacts(row, sample, caps)
	}
	var engine kmtNodePerformance
	if issue := kmtRead(handle, kmtNodePerfData, &engine); issue.Valid() {
		row.Missing["wddm_engine0_clock_mhz"] = issue
	} else if engine.frequencyHz == 0 {
		row.Missing["wddm_engine0_clock_mhz"] = evidence.Unknown
	} else {
		fact(row, "wddm_engine0_clock_mhz", float64(engine.frequencyHz)/1e6)
	}
}

func kmtPerformanceFacts(row evidence.DiagnosticRow, sample kmtAdapterPerformance, caps kmtAdapterCaps) {
	// WDDM provides no per-field validity bits. Preserve ambiguity for zero values
	// unless a positive fan capability confirms that this adapter has a fan.
	if sample.memoryHz > 0 {
		fact(row, "wddm_memory_clock_mhz", float64(sample.memoryHz)/1e6)
	} else {
		row.Missing["wddm_memory_clock_mhz"] = evidence.Unknown
	}
	if sample.temperatureTenthsC > 0 && sample.temperatureTenthsC <= 2000 {
		fact(row, "wddm_temperature_celsius", float64(sample.temperatureTenthsC)/10)
	} else {
		row.Missing["wddm_temperature_celsius"] = evidence.Unknown
	}
	if caps.temperatureWarning > 0 && caps.temperatureWarning <= 2000 {
		fact(row, "wddm_temperature_warning_celsius", float64(caps.temperatureWarning)/10)
	}
	if sample.fanRPM > 0 && sample.fanRPM <= 100000 || sample.fanRPM == 0 && caps.maxFanRPM > 0 && caps.maxFanRPM <= 100000 {
		fact(row, "wddm_main_fan_rpm", sample.fanRPM)
	} else {
		row.Missing["wddm_main_fan_rpm"] = evidence.Unknown
	}
	if sample.powerTenthsPercent > 0 {
		fact(row, "wddm_power_percent", float64(sample.powerTenthsPercent)/10)
	} else {
		row.Missing["wddm_power_percent"] = evidence.Unknown
	}
}
