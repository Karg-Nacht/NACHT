// SPDX-License-Identifier: GPL-3.0-only

package control

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sort"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc/mgr"
)

type Native struct{}

func (Native) Permission() string {
	if windows.GetCurrentProcessToken().IsElevated() {
		return "running with an elevated token; target access is checked by Windows"
	}
	return "standard token; Windows may require administrator privileges for this target"
}

func (Native) ServiceCapability(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	manager, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT|windows.SC_MANAGER_ENUMERATE_SERVICE)
	if err != nil {
		return windowsError(err)
	}
	return windows.CloseServiceHandle(manager)
}

func (Native) Services(ctx context.Context) ([]Service, error) {
	manager, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_ENUMERATE_SERVICE)
	if err != nil {
		return nil, windowsError(err)
	}
	defer windows.CloseServiceHandle(manager)
	result := []Service{}
	buffer := make([]byte, 128<<10)
	var resume uint32
	for {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		var needed, count uint32
		before := resume
		err := windows.EnumServicesStatusEx(manager, windows.SC_ENUM_PROCESS_INFO, windows.SERVICE_WIN32,
			windows.SERVICE_STATE_ALL, &buffer[0], uint32(len(buffer)), &needed, &count, &resume, nil)
		if err != nil && !errors.Is(err, windows.ERROR_MORE_DATA) {
			return result, windowsError(err)
		}
		if int(count) > len(buffer)/int(unsafe.Sizeof(windows.ENUM_SERVICE_STATUS_PROCESS{})) {
			return result, errors.New("invalid SCM enumeration response")
		}
		values := unsafe.Slice((*windows.ENUM_SERVICE_STATUS_PROCESS)(unsafe.Pointer(&buffer[0])), int(count))
		for _, raw := range values {
			result = append(result, Service{
				Name: windows.UTF16PtrToString(raw.ServiceName), DisplayName: windows.UTF16PtrToString(raw.DisplayName),
				Status: stateName(raw.ServiceStatusProcess.CurrentState), PID: raw.ServiceStatusProcess.ProcessId,
			})
		}
		runtime.KeepAlive(buffer)
		if err == nil {
			break
		}
		if resume == before {
			if int(needed) <= len(buffer) || needed > 256<<10 {
				return result, errors.New("SCM enumeration did not make progress")
			}
			buffer = make([]byte, needed)
		}
	}
	sort.Slice(result, func(i, j int) bool { return strings.ToLower(result[i].Name) < strings.ToLower(result[j].Name) })
	return result, nil
}

func (Native) Service(ctx context.Context, name string) (Service, error) {
	if err := ctx.Err(); err != nil {
		return Service{}, err
	}
	handle, err := openService(name, windows.SERVICE_QUERY_STATUS)
	if err != nil {
		return Service{}, err
	}
	defer windows.CloseServiceHandle(handle)
	status, err := queryStatus(handle)
	if err != nil {
		return Service{}, err
	}
	result := Service{Name: name, Status: stateName(status.CurrentState), PID: status.ProcessId}
	configHandle, err := openService(name, windows.SERVICE_QUERY_CONFIG)
	if err == nil {
		service := mgr.Service{Handle: configHandle}
		cfg, configErr := service.Config()
		if configErr == nil {
			result.DisplayName = cfg.DisplayName
			result.StartType = startType(cfg.StartType)
		}
		_ = service.Close()
	}
	return result, ctx.Err()
}

func openService(name string, access uint32) (windows.Handle, error) {
	if err := ValidateServiceName(name); err != nil {
		return 0, err
	}
	service, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return 0, err
	}
	manager, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return 0, windowsError(err)
	}
	defer windows.CloseServiceHandle(manager)
	handle, err := windows.OpenService(manager, service, access)
	return handle, windowsError(err)
}

func queryStatus(handle windows.Handle) (windows.SERVICE_STATUS_PROCESS, error) {
	var status windows.SERVICE_STATUS_PROCESS
	var needed uint32
	err := windows.QueryServiceStatusEx(handle, windows.SC_STATUS_PROCESS_INFO, (*byte)(unsafe.Pointer(&status)), uint32(unsafe.Sizeof(status)), &needed)
	return status, windowsError(err)
}

func stateName(state uint32) string {
	switch state {
	case windows.SERVICE_STOPPED:
		return "stopped"
	case windows.SERVICE_START_PENDING:
		return "starting"
	case windows.SERVICE_STOP_PENDING:
		return "stopping"
	case windows.SERVICE_RUNNING:
		return "running"
	case windows.SERVICE_CONTINUE_PENDING:
		return "resuming"
	case windows.SERVICE_PAUSE_PENDING:
		return "pausing"
	case windows.SERVICE_PAUSED:
		return "paused"
	default:
		return "unknown"
	}
}

func startType(value uint32) string {
	switch value {
	case windows.SERVICE_AUTO_START:
		return "automatic"
	case windows.SERVICE_DEMAND_START:
		return "manual"
	case windows.SERVICE_DISABLED:
		return "disabled"
	case windows.SERVICE_BOOT_START:
		return "boot"
	case windows.SERVICE_SYSTEM_START:
		return "system"
	default:
		return "unknown"
	}
}

func (Native) Prepare(context.Context, Request) (Prepared, error) { return nil, ErrReadOnly }

func windowsError(err error) error {
	if errors.Is(err, windows.ERROR_ACCESS_DENIED) || errors.Is(err, windows.ERROR_PRIVILEGE_NOT_HELD) {
		return fmt.Errorf("%w: Windows rejected target access; check the target permissions or run NACHT with the required privileges: %w", ErrPermission, err)
	}
	return err
}
