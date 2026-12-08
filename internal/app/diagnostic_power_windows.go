// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"context"
	"encoding/binary"
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
	"nacht/internal/evidence"
)

type nativePowerStatus struct {
	AC, BatteryFlag, Percent, Saver   byte
	SecondsRemaining, FullLifeSeconds uint32
}

var batteryInterface = windows.GUID{Data1: 0x72631e54, Data2: 0x78a4, Data3: 0x11d0, Data4: [8]byte{0xbc, 0xf7, 0, 0xaa, 0, 0xb7, 0xb3, 0x2a}}

func collectSystemPower(_ context.Context, _ *App) ([]evidence.DiagnosticRow, error) {
	var value nativePowerStatus
	proc := diagnosticKernel.NewProc("GetSystemPowerStatus")
	ok, _, err := proc.Call(uintptr(unsafe.Pointer(&value)))
	if ok == 0 {
		return nil, err
	}
	return []evidence.DiagnosticRow{powerStatusRow(value)}, nil
}

func powerStatusRow(value nativePowerStatus) evidence.DiagnosticRow {
	row := factRow("system-power")
	textFact(row, "ac_line", map[byte]string{0: "offline", 1: "online"}[value.AC], evidence.Unknown)
	if value.Saver <= 1 {
		fact(row, "battery_saver", value.Saver == 1)
	}
	if value.BatteryFlag == 255 {
		row.Missing["battery_present"], row.Missing["charging"] = evidence.Unknown, evidence.Unknown
	} else if value.BatteryFlag&128 != 0 {
		fact(row, "battery_present", false)
		row.Missing["battery_percent"], row.Missing["remaining_seconds"], row.Missing["charging"] = evidence.NotApplicable, evidence.NotApplicable, evidence.NotApplicable
		return row
	} else {
		fact(row, "battery_present", true)
		fact(row, "charging", value.BatteryFlag&8 != 0)
		fact(row, "charge_low", value.BatteryFlag&2 != 0)
		fact(row, "charge_critical", value.BatteryFlag&4 != 0)
		if value.AC == 0 && value.BatteryFlag&8 == 0 {
			fact(row, "power_state", "battery_power")
		}
	}
	if value.Percent <= 100 {
		fact(row, "battery_percent", value.Percent)
	} else {
		row.Missing["battery_percent"] = evidence.Unknown
	}
	if value.SecondsRemaining != 0xffffffff {
		fact(row, "remaining_seconds", value.SecondsRemaining)
	} else {
		row.Missing["remaining_seconds"] = evidence.Unknown
	}
	return row
}

func collectBatteries(ctx context.Context, _ *App) ([]evidence.DiagnosticRow, error) {
	rows := []evidence.DiagnosticRow{}
	err := eachDeviceInterface(ctx, &batteryInterface, 16, func(path, instance string, index int) {
		id := fmt.Sprintf("battery-%d", index)
		if instance != "" {
			id = privateIdentity("device", instance)
		}
		row := factRow(id)
		err := readBattery(ctx, path, row)
		if err != nil {
			row.Reason, row.Native = storageReason(err), windowsErrorCode(err)
		}
		rows = append(rows, row)
		publishDiagnostic(ctx, rows)
	})
	if err == nil && len(rows) == 0 {
		return rows, evidence.NotApplicable
	}
	return rows, err
}

func readBattery(ctx context.Context, path string, row evidence.DiagnosticRow) error {
	handle, err := openLocalDevice(path, windows.GENERIC_READ)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(handle)
	const queryTag, queryInformation, queryStatus = 0x294040, 0x294044, 0x29404c
	var tag [4]byte
	n, err := storageControl(ctx, handle, queryTag, []byte{0, 0, 0, 0}, tag[:])
	if err != nil {
		return err
	}
	le := binary.LittleEndian
	if n != 4 {
		return evidence.Malformed
	}
	if le.Uint32(tag[:]) == 0 {
		return evidence.ObjectAbsent
	}
	var request [20]byte
	copy(request[:], tag[:])
	var info [36]byte
	n, err = storageControl(ctx, handle, queryInformation, request[:12], info[:])
	unit := ""
	if err != nil {
		row.Missing["capacity_unit"] = storageReason(err)
	} else if n != 36 {
		row.Missing["capacity_unit"] = evidence.Malformed
	} else {
		unit = "_mwh"
		if le.Uint32(info[:])&0x40000000 != 0 {
			unit = "_relative_units"
		}
		batteryCapacity(row, "design_capacity"+unit, le.Uint32(info[12:]))
		batteryCapacity(row, "full_charge_capacity"+unit, le.Uint32(info[16:]))
		fact(row, "system_battery", le.Uint32(info[:])&0x80000000 != 0)
		if cycles := le.Uint32(info[32:]); cycles != 0 {
			fact(row, "cycle_count", cycles)
		} else {
			row.Missing["cycle_count"] = evidence.Unknown
		}
	}
	var state [16]byte
	n, err = storageControl(ctx, handle, queryStatus, request[:], state[:])
	if err != nil {
		return err
	}
	if n != 16 {
		return evidence.Malformed
	}
	flags := le.Uint32(state[:])
	fact(row, "charging", flags&4 != 0)
	fact(row, "discharging", flags&2 != 0)
	fact(row, "on_line", flags&1 != 0)
	fact(row, "critical", flags&8 != 0)
	if unit != "" {
		batteryCapacity(row, "remaining_capacity"+unit, le.Uint32(state[4:]))
	} else {
		row.Missing["remaining_capacity"] = evidence.Unknown
	}
	return nil
}

func batteryCapacity(row evidence.DiagnosticRow, field string, value uint32) {
	if value == 0xffffffff {
		row.Missing[field] = evidence.Unknown
	} else {
		fact(row, field, value)
	}
}
