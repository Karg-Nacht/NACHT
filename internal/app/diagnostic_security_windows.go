// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"nacht/internal/evidence"
)

func collectWSC(ctx context.Context, _ *App) ([]evidence.DiagnosticRow, error) {
	const antivirus = 4
	rows := []evidence.DiagnosticRow{}
	proc := windows.NewLazySystemDLL("wscapi.dll").NewProc("WscGetSecurityProviderHealth")
	if err := proc.Find(); err != nil {
		return nil, evidence.SourceAbsent
	}
	row := factRow("aggregate-antivirus")
	for index, name := range []string{"firewall", "antivirus"} {
		var state uint32
		mask := []uintptr{1, antivirus}[index]
		code, _, _ := proc.Call(mask, uintptr(unsafe.Pointer(&state)))
		switch code {
		case 0:
			textFact(row, name, map[uint32]string{0: "good", 1: "not_monitored", 2: "poor", 3: "snoozed"}[state], evidence.Unknown)
		case 1:
			row.Missing[name] = evidence.Disabled
		default:
			row.Missing[name] = diagnosticMissing(oleStatus(code))
		}
	}
	rows = append(rows, row)
	publishDiagnostic(ctx, rows)
	products, err := readWSCProducts(ctx)
	return append(rows, products...), err
}

func readWSCProducts(ctx context.Context) ([]evidence.DiagnosticRow, error) {
	const antivirus = 4
	rows := []evidence.DiagnosticRow{}
	err := func() error {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		err := ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED)
		if err != nil && underlyingCOMCode(err) != 1 {
			return err
		}
		defer ole.CoUninitialize()
		class, err := ole.CLSIDFromString("{17072F7B-9ABE-4A74-A261-1EB76B55107A}")
		if err != nil {
			return err
		}
		iid, err := ole.CLSIDFromString("{722A338C-6E8E-4E72-AC27-1417FB0C81C2}")
		if err != nil {
			return err
		}
		handle, err := ole.CreateInstance(class, iid)
		if err != nil {
			return err
		}
		list := (*nativeCOMInterface)(unsafe.Pointer(handle))
		defer list.release()
		code, _, _ := syscall.SyscallN(list.table[7], uintptr(unsafe.Pointer(list)), antivirus)
		if int32(code) < 0 {
			return oleStatus(code)
		}
		var n int32
		code, _, _ = syscall.SyscallN(list.table[8], uintptr(unsafe.Pointer(list)), uintptr(unsafe.Pointer(&n)))
		if int32(code) < 0 {
			return oleStatus(code)
		}
		if n < 0 {
			return evidence.Malformed
		}
		for i := int32(0); i < min(n, 64); i++ {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			var product *nativeCOMInterface
			code, _, _ = syscall.SyscallN(list.table[9], uintptr(unsafe.Pointer(list)), uintptr(i), uintptr(unsafe.Pointer(&product)))
			if int32(code) < 0 {
				return oleStatus(code)
			}
			if product == nil {
				return evidence.Malformed
			}
			rows = append(rows, nativeWSCProduct(product, i))
			product.release()
		}
		if n > 64 {
			return evidence.Budget
		}
		return nil
	}()
	return rows, err
}

func nativeWSCProduct(product *nativeCOMInterface, index int32) evidence.DiagnosticRow {
	row := factRow(fmt.Sprintf("registered-antivirus-%d", index))
	var name *uint16
	status, _, _ := syscall.SyscallN(product.table[7], uintptr(unsafe.Pointer(product)), uintptr(unsafe.Pointer(&name)))
	if int32(status) >= 0 && name != nil {
		textFact(row, "product_name", ole.BstrToString(name), evidence.Unknown)
		ole.SysFreeString((*int16)(unsafe.Pointer(name)))
	} else {
		row.Missing["product_name"] = evidence.Unknown
	}
	for i, field := range []string{"product_state", "signature_state"} {
		var value uint32
		status, _, _ := syscall.SyscallN(product.table[8+i], uintptr(unsafe.Pointer(product)), uintptr(unsafe.Pointer(&value)))
		labels := [][]string{{"on", "off", "snoozed", "expired"}, {"out_of_date", "up_to_date"}}[i]
		if int32(status) >= 0 && int(value) < len(labels) {
			fact(row, field, labels[value])
		} else {
			row.Missing[field] = evidence.Unknown
		}
	}
	return row
}

func collectFirewall(ctx context.Context, _ *App) ([]evidence.DiagnosticRow, error) {
	rows := []evidence.DiagnosticRow{}
	err := automation("HNetCfg.FwPolicy2", func(policy *ole.IDispatch) error {
		active, activeErr := oleutil.GetProperty(policy, "CurrentProfileTypes")
		var activeMask int64
		if activeErr == nil {
			activeMask = active.Val
			active.Clear()
		}
		for i, profile := range []string{"domain", "private", "public"} {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			mask := int32(1 << i)
			row := factRow(profile)
			if activeErr != nil {
				row.Missing["active_profile"] = diagnosticMissing(activeErr)
			} else {
				fact(row, "active_profile", activeMask&int64(mask) != 0)
			}
			value, err := automationProperty(policy, "FirewallEnabled", mask)
			if enabled, ok := value.(bool); err == nil && ok {
				fact(row, "enabled", enabled)
			} else if err == nil {
				row.Missing["enabled"] = evidence.Malformed
			} else {
				row.Missing["enabled"] = diagnosticMissing(err)
			}
			rows = append(rows, row)
		}
		return nil
	})
	return rows, err
}

type defenderStatus struct {
	AMRunningMode, AMProductVersion, AntivirusSignatureVersion, AntivirusSignatureLastUpdated string
	AMServiceEnabled, AntivirusEnabled, RealTimeProtectionEnabled, BehaviorMonitorEnabled,
	OnAccessProtectionEnabled, IoavProtectionEnabled, IsTamperProtected *bool
}

func collectDefender(ctx context.Context, a *App) ([]evidence.DiagnosticRow, error) {
	const fields = "AMRunningMode, AMProductVersion, AntivirusSignatureVersion, AntivirusSignatureLastUpdated, AMServiceEnabled, AntivirusEnabled, RealTimeProtectionEnabled, BehaviorMonitorEnabled, OnAccessProtectionEnabled, IoavProtectionEnabled, IsTamperProtected"
	status, err := readWMI[defenderStatus](ctx, a.Registry(), "SELECT "+fields+" FROM MSFT_MpComputerStatus", `root\Microsoft\Windows\Defender`)
	if err != nil || len(status) == 0 {
		if err == nil {
			err = evidence.ObjectAbsent
		}
		return nil, err
	}
	if len(status) != 1 {
		return nil, evidence.Malformed
	}
	data := status[0]
	row := factRow("microsoft-defender")
	textFact(row, "running_mode", data.AMRunningMode, evidence.Unknown)
	textFact(row, "product_version", data.AMProductVersion, evidence.Unknown)
	textFact(row, "signature_version", data.AntivirusSignatureVersion, evidence.Unknown)
	textFact(row, "signatures_last_updated_dmtf", data.AntivirusSignatureLastUpdated, evidence.Unknown)
	for name, value := range map[string]*bool{"service_enabled": data.AMServiceEnabled, "antivirus_enabled": data.AntivirusEnabled,
		"real_time_enabled": data.RealTimeProtectionEnabled, "behavior_monitor_enabled": data.BehaviorMonitorEnabled,
		"on_access_enabled": data.OnAccessProtectionEnabled, "download_scan_enabled": data.IoavProtectionEnabled, "tamper_protection": data.IsTamperProtected} {
		optionalMetric(row, name, value)
	}
	return []evidence.DiagnosticRow{row}, nil
}

func collectPlatformProtection(ctx context.Context, _ *App) ([]evidence.DiagnosticRow, error) {
	boot, bootErr := secureBootRow()
	publishDiagnostic(ctx, []evidence.DiagnosticRow{boot})
	if ctx.Err() != nil {
		return []evidence.DiagnosticRow{boot}, ctx.Err()
	}
	tpm, tpmErr := tpmRow()
	return []evidence.DiagnosticRow{boot, tpm}, errors.Join(bootErr, tpmErr)
}

func secureBootRow() (evidence.DiagnosticRow, error) {
	row := factRow("secure-boot")
	readFirmware := diagnosticKernel.NewProc("GetFirmwareType")
	if err := readFirmware.Find(); err != nil {
		row.Reason = evidence.SourceAbsent
		return row, evidence.SourceAbsent
	}
	var firmware uint32
	ok, _, err := readFirmware.Call(uintptr(unsafe.Pointer(&firmware)))
	if ok == 0 {
		row.Reason, row.Native = diagnosticMissing(err), windowsErrorCode(err)
		return row, err
	}
	switch firmware {
	case 1:
		fact(row, "firmware", "legacy_bios")
		row.Missing["secure_boot_enabled"] = evidence.NotApplicable
		return row, nil
	case 2:
		fact(row, "firmware", "UEFI")
	default:
		row.Missing["firmware"] = evidence.Unknown
		return row, evidence.Unknown
	}
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Control\SecureBoot\State`, registry.QUERY_VALUE)
	if err == nil {
		var data uint64
		data, _, err = key.GetIntegerValue("UEFISecureBootEnabled")
		key.Close()
		if err == nil {
			if data > 1 {
				err = evidence.Malformed
			} else {
				fact(row, "secure_boot_enabled", data == 1)
				return row, nil
			}
		}
	}
	row.Missing["secure_boot_enabled"] = diagnosticMissing(err)
	row.Native = windowsErrorCode(err)
	return row, err
}

func tpmRow() (evidence.DiagnosticRow, error) {
	row := factRow("tpm")
	proc := windows.NewLazySystemDLL("tbs.dll").NewProc("Tbsi_GetDeviceInfo")
	if err := proc.Find(); err != nil {
		row.Reason = evidence.SourceAbsent
		return row, evidence.SourceAbsent
	}
	var data [4]uint32
	code, _, _ := proc.Call(uintptr(unsafe.Sizeof(data)), uintptr(unsafe.Pointer(&data[0])))
	switch uint32(code) {
	case 0:
		if data[0] != 1 {
			row.Reason = evidence.Malformed
			return row, evidence.Malformed
		}
		fact(row, "present", true)
		textFact(row, "tpm_version", map[uint32]string{1: "1.2", 2: "2.0"}[data[1]], evidence.Unknown)
		textFact(row, "interface_type", map[uint32]string{1: "io_port_or_mmio", 2: "trustzone", 3: "hardware", 4: "software_emulator", 5: "spb"}[data[2]], evidence.Unknown)
		if data[2] == 4 {
			fact(row, "emulated", true)
		} else {
			row.Missing["virtual_tpm"] = evidence.Unknown
		}
		return row, nil
	case 0x8028400f:
		fact(row, "present", false)
		row.Native = &evidence.NativeCode{Domain: "tbs", Code: uint32(code)}
		return row, nil
	}
	reason := map[uint32]evidence.Reason{0x80284008: evidence.Transient, 0x80284010: evidence.Disabled, 0x80284012: evidence.Restricted}[uint32(code)]
	if !reason.Valid() {
		reason = evidence.Unknown
	}
	row.Reason, row.Native = reason, &evidence.NativeCode{Domain: "tbs", Code: uint32(code)}
	return row, errorsWithCode(reason, "tbs", code)
}

func collectBitLocker(ctx context.Context, _ *App) ([]evidence.DiagnosticRow, error) {
	rows := []evidence.DiagnosticRow{}
	err := automation("WbemScripting.SWbemLocator", func(locator *ole.IDispatch) error {
		return withDispatch(oleutil.CallMethod(locator, "ConnectServer", ".", `root\CIMV2\Security\MicrosoftVolumeEncryption`))(func(service *ole.IDispatch) error {
			return withDispatch(oleutil.CallMethod(service, "ExecQuery", "SELECT DeviceID FROM Win32_EncryptableVolume"))(func(volumes *ole.IDispatch) error {
				count, err := oleutil.GetProperty(volumes, "Count")
				if err != nil {
					return err
				}
				n := count.Val
				count.Clear()
				if n < 0 {
					return evidence.Malformed
				}
				for i := int64(0); i < min(64, n); i++ {
					if ctx.Err() != nil {
						return ctx.Err()
					}
					err := withDispatch(oleutil.CallMethod(volumes, "ItemIndex", int32(i)))(func(volume *ole.IDispatch) error {
						id := strings.TrimRight(shortcutProperty(volume, "DeviceID"), "\\")
						if !strings.HasPrefix(id, `\\?\Volume{`) || len(id) != 48 || !strings.HasSuffix(id, "}") {
							return evidence.Malformed
						}
						row := factRow(id)
						readFVE(volume, row, "GetProtectionStatus", map[string]string{"protection_status": "ProtectionStatus"})
						readFVE(volume, row, "GetConversionStatus", map[string]string{"conversion_status": "ConversionStatus", "encrypted_percentage": "EncryptionPercentage"})
						readFVE(volume, row, "GetLockStatus", map[string]string{"lock_status": "LockStatus"})
						interpretVolumeProtection(row)
						rows = append(rows, row)
						return nil
					})
					if err != nil {
						return err
					}
					publishDiagnostic(ctx, rows)
				}
				if n > 64 {
					return evidence.Budget
				}
				if n == 0 {
					return evidence.ObjectAbsent
				}
				return nil
			})
		})
	})
	return rows, err
}

func readFVE(volume *ole.IDispatch, row evidence.DiagnosticRow, method string, fields map[string]string) {
	err := withDispatch(oleutil.CallMethod(volume, "ExecMethod_", method))(func(result *ole.IDispatch) error {
		v, err := oleutil.GetProperty(result, "ReturnValue")
		if err != nil {
			return err
		}
		code := uint32(v.Val)
		v.Clear()
		if code != 0 {
			reason := map[uint32]evidence.Reason{0x80070005: evidence.Restricted, 0x80310000: evidence.Restricted, 0x80070032: evidence.Unsupported}[code]
			if !reason.Valid() {
				reason = evidence.Unknown
			}
			return errorsWithCode(reason, "fve", uintptr(code))
		}
		for field, key := range fields {
			value, err := automationProperty(result, key)
			if err != nil || value == nil {
				row.Missing[field] = evidence.Unknown
			} else {
				fact(row, field, value)
			}
		}
		return nil
	})
	if err != nil {
		for field := range fields {
			row.Missing[field] = diagnosticMissing(err)
		}
		if row.Native == nil {
			row.Native = windowsErrorCode(err)
		}
	}
}

func interpretVolumeProtection(row evidence.DiagnosticRow) {
	v := row.Values
	for field, label := range map[string]string{"conversion_status": "conversion", "protection_status": "protection", "lock_status": "lock"} {
		codes := map[string]map[string]string{
			"conversion_status": {"0": "fully_decrypted", "1": "fully_encrypted", "2": "encryption_in_progress", "3": "decryption_in_progress", "4": "encryption_paused", "5": "decryption_paused"},
			"protection_status": {"0": "off", "1": "on"},
			"lock_status":       {"0": "unlocked", "1": "locked"},
		}
		if v[field] != "" {
			textFact(row, label, codes[field][v[field]], evidence.Unknown)
		}
	}
	if v["conversion_status"] == "1" && v["protection_status"] == "0" {
		fact(row, "fully_encrypted_with_protection_off", true)
	}
}
