// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"nacht/internal/evidence"
)

type diagnosticNativeError struct {
	reason evidence.Reason
	code   evidence.NativeCode
}

func (e diagnosticNativeError) Error() string {
	return fmt.Sprintf("%s (%s 0x%08x)", e.reason, e.code.Domain, e.code.Code)
}
func (e diagnosticNativeError) Unwrap() error { return e.reason }

func errorsWithCode(reason evidence.Reason, domain string, code uintptr) error {
	return diagnosticNativeError{reason, evidence.NativeCode{Domain: domain, Code: uint32(code)}}
}

func oleStatus(code uintptr) error {
	switch uint32(code) {
	case 0x80070005:
		return errorsWithCode(evidence.Restricted, "hresult", code)
	case 0x80040154, 0x80004002, 0x8002801d:
		return errorsWithCode(evidence.SourceAbsent, "hresult", code)
	case 0x80070422, 0x80070426:
		return errorsWithCode(evidence.Disabled, "hresult", code)
	default:
		return errorsWithCode(evidence.Transient, "hresult", code)
	}
}

type scmConfiguration struct {
	start                     string
	binary, group, account    string
	dependencies              []string
	serviceType, errorControl uint32
	triggerErr, delayErr      error
}

func readSCMConfig(manager windows.Handle, name string) (scmConfiguration, error) {
	var result scmConfiguration
	target, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return result, err
	}
	service, err := windows.OpenService(manager, target, windows.SERVICE_QUERY_CONFIG)
	if err != nil {
		return result, err
	}
	defer windows.CloseServiceHandle(service)
	var n uint32
	err = windows.QueryServiceConfig(service, nil, 0, &n)
	if !errors.Is(err, windows.ERROR_INSUFFICIENT_BUFFER) {
		return result, err
	}
	if n < uint32(unsafe.Sizeof(windows.QUERY_SERVICE_CONFIG{})) || n > 8192 {
		return result, evidence.Malformed
	}
	buf := make([]byte, n)
	raw := (*windows.QUERY_SERVICE_CONFIG)(unsafe.Pointer(&buf[0]))
	if err := windows.QueryServiceConfig(service, raw, n, &n); err != nil {
		return result, err
	}
	result.serviceType, result.errorControl = raw.ServiceType, raw.ErrorControl
	result.binary = boundedWidePointer(buf, raw.BinaryPathName)
	result.group = boundedWidePointer(buf, raw.LoadOrderGroup)
	result.account = boundedWidePointer(buf, raw.ServiceStartName)
	if ptr := raw.Dependencies; ptr != nil {
		start, address := uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(ptr))
		if address >= start && address-start < uintptr(len(buf)) && (address-start)%2 == 0 {
			values := unsafe.Slice(ptr, (len(buf)-int(address-start))/2)
			for len(values) > 0 && values[0] != 0 && len(result.dependencies) < 64 {
				end := 0
				for end < len(values) && values[end] != 0 {
					end++
				}
				if end == len(values) {
					break
				}
				result.dependencies = append(result.dependencies, windows.UTF16ToString(values[:end]))
				values = values[end+1:]
			}
		}
	}
	startType := raw.StartType
	runtime.KeepAlive(buf)
	result.start = map[uint32]string{0: "boot", 1: "system", 2: "automatic", 3: "manual", 4: "disabled"}[startType]
	if startType == windows.SERVICE_AUTO_START {
		var delay [4]byte
		result.delayErr = windows.QueryServiceConfig2(service, windows.SERVICE_CONFIG_DELAYED_AUTO_START_INFO, &delay[0], 4, &n)
		if result.delayErr == nil && binary.LittleEndian.Uint32(delay[:]) != 0 {
			result.start = "delayed_automatic"
		}
	}
	if startType == windows.SERVICE_DEMAND_START {
		var trigger [256]byte
		result.triggerErr = windows.QueryServiceConfig2(service, windows.SERVICE_CONFIG_TRIGGER_INFO, &trigger[0], uint32(len(trigger)), &n)
		if errors.Is(result.triggerErr, windows.ERROR_INSUFFICIENT_BUFFER) && n <= 16<<10 && n > uint32(len(trigger)) {
			full := make([]byte, n)
			result.triggerErr = windows.QueryServiceConfig2(service, windows.SERVICE_CONFIG_TRIGGER_INFO, &full[0], n, &n)
			copy(trigger[:4], full[:4])
		}
		if result.triggerErr == nil && binary.LittleEndian.Uint32(trigger[:]) > 0 {
			result.start = "trigger_start"
		}
	}
	return result, nil
}

func fallbackSCM(ctx context.Context, names map[string]bool) (map[string]scmConfiguration, error) {
	out := make(map[string]scmConfiguration, len(names))
	manager, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return out, err
	}
	defer windows.CloseServiceHandle(manager)
	var failure error
	for name := range names {
		if ctx.Err() != nil {
			return out, ctx.Err()
		}
		if len(out) >= inventoryLimit {
			return out, evidence.Budget
		}
		config, err := readSCMConfig(manager, name)
		if err == nil {
			out[name] = config
		} else if failure == nil {
			failure = err
		}
	}
	return out, failure
}

func collectSCMDiagnostics(ctx context.Context, a *App) ([]evidence.DiagnosticRow, error) {
	services, listErr := a.Services(ctx)
	manager, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return nil, err
	}
	defer windows.CloseServiceHandle(manager)
	rows := make([]evidence.DiagnosticRow, 0, len(services))
	for _, service := range services {
		if ctx.Err() != nil {
			return rows, ctx.Err()
		}
		if len(rows) == inventoryLimit {
			return rows, evidence.Budget
		}
		row := factRow(service.Name)
		fact(row, "display_name", service.DisplayName)
		textFact(row, "service_status", service.Status, evidence.Unknown)
		cfg, err := readSCMConfig(manager, service.Name)
		if err != nil {
			row.Reason, row.Native = windowsMissing(windowsInventoryError(err)), windowsErrorCode(err)
		} else {
			fact(row, "service_type", cfg.serviceType)
			fact(row, "error_control", cfg.errorControl)
			textFact(row, "start_type", cfg.start, evidence.Unknown)
			if cfg.delayErr != nil {
				row.Missing["delayed_start"] = windowsMissing(windowsInventoryError(cfg.delayErr))
			}
			if cfg.triggerErr != nil {
				row.Missing["trigger_presence"] = windowsMissing(windowsInventoryError(cfg.triggerErr))
			}
			fact(row, "load_order_group", cfg.group)
			fact(row, "dependencies", cfg.dependencies)
			account := strings.ToLower(cfg.account)
			switch {
			case account == "localsystem" || account == "nt authority\\localservice" || account == "nt authority\\networkservice":
				fact(row, "account_kind", account)
			case strings.HasPrefix(account, "nt service\\"):
				fact(row, "account_kind", "virtual_service_account")
			case account != "":
				fact(row, "account_kind", "configured_account")
			}
			target, _ := commandTarget(cfg.binary)
			if target != "" {
				base := filepath.Base(target)
				if strings.EqualFold(base, "svchost.exe") {
					fact(row, "shared_host", base)
					dll, err := registry.OpenKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Services\`+service.Name+`\Parameters`, registry.QUERY_VALUE)
					if err == nil {
						name, _, readErr := dll.GetStringValue("ServiceDll")
						dll.Close()
						err = readErr
						if err == nil && name != "" {
							fact(row, "service_module", filepath.Base(name))
						}
					}
					if err != nil {
						row.Missing["service_module"] = diagnosticMissing(err)
					}
				} else {
					fact(row, "configured_binary", base)
				}
			} else {
				row.Missing["configured_binary"] = evidence.Unknown
			}
		}
		rows = append(rows, row)
		if len(rows)%64 == 0 {
			publishDiagnostic(ctx, rows)
		}
	}
	return rows, listErr
}

func diagnosticMissing(err error) evidence.Reason {
	if errors.Is(err, windows.ERROR_FILE_NOT_FOUND) || errors.Is(err, windows.ERROR_PATH_NOT_FOUND) ||
		errors.Is(err, windows.ERROR_NOT_FOUND) || errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return evidence.ObjectAbsent
	}
	return windowsMissing(windowsInventoryError(err))
}
