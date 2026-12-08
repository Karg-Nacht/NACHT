// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"math/bits"
	"unsafe"

	"golang.org/x/sys/windows"
	"nacht/internal/evidence"
)

var (
	diagnosticKernel    = windows.NewLazySystemDLL("kernel32.dll")
	processorInfoEx     = diagnosticKernel.NewProc("GetLogicalProcessorInformationEx")
	firmwareTable       = diagnosticKernel.NewProc("GetSystemFirmwareTable")
	performanceInfoProc = diagnosticKernel.NewProc("K32GetPerformanceInfo")
)

type nativePerformanceInfo struct {
	Size                                                                   uint32
	CommitTotal, CommitLimit, CommitPeak, PhysicalTotal, PhysicalAvailable uintptr
	SystemCache, KernelTotal, KernelPaged, KernelNonpaged, PageSize        uintptr
	Handles, Processes, Threads                                            uint32
}

func collectCommit(_ context.Context, _ *App) ([]evidence.DiagnosticRow, error) {
	var info nativePerformanceInfo
	info.Size = uint32(unsafe.Sizeof(info))
	ok, _, err := performanceInfoProc.Call(uintptr(unsafe.Pointer(&info)), uintptr(info.Size))
	if ok == 0 {
		return nil, err
	}
	value, err := commitRow(info)
	if err != nil {
		return nil, err
	}
	return []evidence.DiagnosticRow{value}, nil
}

func commitRow(info nativePerformanceInfo) (evidence.DiagnosticRow, error) {
	row := factRow("system")
	if info.PageSize == 0 || info.CommitTotal > info.CommitLimit {
		return row, evidence.Malformed
	}
	for name, pages := range map[string]uintptr{
		"commit_total_bytes": info.CommitTotal, "commit_limit_bytes": info.CommitLimit,
		"commit_peak_bytes": info.CommitPeak, "commit_headroom_bytes": info.CommitLimit - info.CommitTotal,
		"physical_available_bytes": info.PhysicalAvailable, "system_cache_bytes": info.SystemCache,
	} {
		if uint64(pages) > math.MaxUint64/uint64(info.PageSize) {
			return row, evidence.Malformed
		}
		fact(row, name, uint64(pages)*uint64(info.PageSize))
	}
	fact(row, "page_bytes", info.PageSize)
	fact(row, "handle_count", info.Handles)
	fact(row, "process_count", info.Processes)
	fact(row, "thread_count", info.Threads)
	return row, nil
}

func collectTopology(_ context.Context, _ *App) ([]evidence.DiagnosticRow, error) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		return nil, evidence.Unsupported
	}
	var size uint32
	_, _, err := processorInfoEx.Call(0xffff, 0, uintptr(unsafe.Pointer(&size)))
	if !errors.Is(err, windows.ERROR_INSUFFICIENT_BUFFER) {
		return nil, err
	}
	if size < 8 || size > 1<<20 {
		return nil, evidence.Malformed
	}
	buf := make([]byte, size)
	ok, _, err := processorInfoEx.Call(0xffff, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	if ok == 0 {
		return nil, err
	}
	if int(size) > len(buf) {
		return nil, evidence.Malformed
	}
	return topologyRows(buf[:size])
}

func topologyRows(buf []byte) ([]evidence.DiagnosticRow, error) {
	var rows []evidence.DiagnosticRow
	cores, logical := 0, 0
	le := binary.LittleEndian
	for len(buf) != 0 {
		if len(buf) < 8 || len(rows) >= evidence.DiagnosticRowLimit-1 {
			if len(buf) < 8 {
				return rows, evidence.Malformed
			}
			return rows, evidence.Budget
		}
		kind, n := le.Uint32(buf), int(le.Uint32(buf[4:]))
		if n < 8 || n > len(buf) {
			return rows, evidence.Malformed
		}
		value := buf[8:n]
		buf = buf[n:]
		row := factRow(fmt.Sprintf("relationship-%d", len(rows)+1))
		switch kind {
		case 0, 1, 2, 6:
			if len(value) < 24 {
				return rows, evidence.Malformed
			}
			offset := 24
			if kind == 2 {
				offset = 32
			}
			if len(value) < offset {
				return rows, evidence.Malformed
			}
			count := int(le.Uint16(value[offset-2:]))
			if count == 0 && (kind == 1 || kind == 2) {
				count = 1
			}
			if count < 1 || count > (len(value)-offset)/16 {
				return rows, evidence.Malformed
			}
			affinity := make([]string, count)
			for i := range affinity {
				data := value[offset+i*16:]
				mask := le.Uint64(data)
				affinity[i] = fmt.Sprintf("%d:%016x", le.Uint16(data[8:]), mask)
				if kind == 0 {
					logical += bits.OnesCount64(mask)
				}
			}
			fact(row, "group_masks", affinity)
			switch kind {
			case 0:
				cores++
				fact(row, "kind", "core")
				fact(row, "efficiency_class", value[1])
			case 1, 6:
				fact(row, "kind", "numa")
				fact(row, "node", le.Uint32(value))
			case 2:
				fact(row, "kind", "cache")
				fact(row, "level", value[0])
				fact(row, "cache_bytes", le.Uint32(value[4:]))
				fact(row, "cache_type", le.Uint32(value[8:]))
			}
			rows = append(rows, row)
		case 4:
			if len(value) < 24 {
				return rows, evidence.Malformed
			}
			count := int(le.Uint16(value[2:]))
			if count == 0 || count > (len(value)-24)/48 {
				return rows, evidence.Malformed
			}
			for i := 0; i < count; i++ {
				if len(rows) >= evidence.DiagnosticRowLimit-1 {
					return rows, evidence.Budget
				}
				data := value[24+i*48:]
				row := factRow(fmt.Sprintf("group-%d", i))
				fact(row, "kind", "processor_group")
				fact(row, "active_logical_processors", data[1])
				fact(row, "maximum_logical_processors", data[0])
				rows = append(rows, row)
			}
		}
	}
	if cores == 0 {
		return rows, evidence.Malformed
	}
	total := factRow("cpu")
	fact(total, "physical_cores", cores)
	fact(total, "logical_processors", logical)
	return append([]evidence.DiagnosticRow{total}, rows...), nil
}

func collectSMBIOS(_ context.Context, _ *App) ([]evidence.DiagnosticRow, error) {
	const rsmb = 0x52534d42
	size, _, err := firmwareTable.Call(rsmb, 0, 0, 0)
	if size == 0 {
		return nil, err
	}
	if size < 8 || size > 1<<20 {
		return nil, evidence.Malformed
	}
	buf := make([]byte, size)
	n, _, err := firmwareTable.Call(rsmb, 0, uintptr(unsafe.Pointer(&buf[0])), size)
	if n == 0 {
		return nil, err
	}
	if n != size {
		return nil, evidence.Transient
	}
	return smbiosRows(buf)
}

func smbiosRows(buf []byte) ([]evidence.DiagnosticRow, error) {
	le := binary.LittleEndian
	if len(buf) < 8 || uint64(le.Uint32(buf[4:])) != uint64(len(buf)-8) {
		return nil, evidence.Malformed
	}
	buf = buf[8:]
	rows := []evidence.DiagnosticRow{}
	for len(buf) != 0 {
		if len(buf) < 4 || buf[1] < 4 || int(buf[1]) > len(buf) {
			return rows, evidence.Malformed
		}
		n := int(buf[1])
		end := bytes.Index(buf[n:], []byte{0, 0})
		if end < 0 {
			return rows, evidence.Malformed
		}
		table := bytes.Split(buf[n:n+end], []byte{0})
		getText := func(index byte) string {
			if index == 0 || int(index) > len(table) {
				return ""
			}
			return string(bytes.ToValidUTF8(table[index-1], []byte("?")))
		}
		row := factRow(fmt.Sprintf("smbios-%04x", le.Uint16(buf[2:])))
		switch buf[0] {
		case 0, 2:
			if n < 6 {
				return rows, evidence.Malformed
			}
			fact(row, "kind", map[byte]string{0: "bios", 2: "board"}[buf[0]])
			textFact(row, "manufacturer", getText(buf[4]), evidence.Unknown)
			textFact(row, "version_or_product", getText(buf[5]), evidence.Unknown)
			if buf[0] == 0 {
				if n > 8 {
					textFact(row, "release_date", getText(buf[8]), evidence.Unknown)
				} else {
					row.Missing["release_date"] = evidence.Unknown
				}
			}
			rows = append(rows, row)
		case 17:
			if n < 21 {
				return rows, evidence.Malformed
			}
			size := le.Uint16(buf[12:])
			if size == 0 {
				fact(row, "kind", "memory_slot")
				fact(row, "populated", false)
				textFact(row, "device_locator", getText(buf[16]), evidence.Unknown)
				rows = append(rows, row)
			} else {
				fact(row, "kind", "memory_device")
				fact(row, "populated", true)
				switch {
				case size == 0xffff, size == 0x7fff && n < 32:
					row.Missing["capacity_bytes"] = evidence.Unknown
				case size == 0x7fff:
					fact(row, "capacity_bytes", uint64(le.Uint32(buf[28:])&0x7fffffff)<<20)
				case size&0x8000 != 0:
					fact(row, "capacity_bytes", uint64(size&0x7fff)<<10)
				default:
					fact(row, "capacity_bytes", uint64(size)<<20)
				}
				textFact(row, "device_locator", getText(buf[16]), evidence.Unknown)
				if buf[18] <= 2 {
					row.Missing["memory_type_smbios"] = evidence.Unknown
				} else {
					fact(row, "memory_type_smbios", buf[18])
				}
				if n >= 24 {
					textFact(row, "manufacturer", getText(buf[23]), evidence.Unknown)
				}
				speed := uint32(0)
				if n >= 34 {
					speed = uint32(le.Uint16(buf[32:]))
					if speed == 65535 {
						speed = 0
						if n >= 92 {
							speed = le.Uint32(buf[88:])
						}
					}
				}
				if speed == 0 {
					row.Missing["configured_megatransfers_per_second"] = evidence.Unknown
				} else {
					fact(row, "configured_megatransfers_per_second", speed)
				}
				rows = append(rows, row)
			}
		case 127:
			return rows, nil
		}
		if len(rows) >= 512 {
			return rows, evidence.Budget
		}
		buf = buf[n+end+2:]
	}
	return rows, evidence.Partial
}
