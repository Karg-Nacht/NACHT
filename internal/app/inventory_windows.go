// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/go-ole/go-ole"
	"github.com/yusufpapurcu/wmi"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"nacht/internal/control"
	"nacht/internal/core"
	"nacht/internal/evidence"
	"nacht/internal/localexec"
	"nacht/internal/scan"
	"nacht/internal/telemetry"
)

const inventoryLimit = 1024

func windowsInventoryError(err error) error {
	if code := underlyingCOMCode(err); code != 0 {
		switch code {
		case 0x80070005, 0x80041003:
			return errors.Join(control.ErrPermission, err)
		case 0x80070422:
			return errors.Join(evidence.Disabled, err)
		case 0x80070424, 0x80040154, 0x8004100e, 0x80041010:
			return errors.Join(evidence.SourceAbsent, err)
		}
	}
	var com *ole.OleError
	if errors.Is(err, os.ErrPermission) || errors.Is(err, windows.ERROR_PRIVILEGE_NOT_HELD) ||
		errors.As(err, &com) && (com.Code() == 0x80070005 || com.Code() == 0x80041003) {
		return errors.Join(control.ErrPermission, err)
	}
	return err
}

func windowsMissing(err error) evidence.Reason {
	switch {
	case errors.Is(err, control.ErrPermission):
		return evidence.Restricted
	case errors.Is(err, control.ErrUnsupported), errors.Is(err, windows.ERROR_NOT_SUPPORTED):
		return evidence.Unsupported
	case errors.Is(err, telemetry.ErrDisabled):
		return evidence.Disabled
	}
	return evidence.FromError(err)
}

func windowsErrorCode(err error) *evidence.NativeCode {
	var native diagnosticNativeError
	if errors.As(err, &native) {
		return &native.code
	}
	if code := underlyingCOMCode(err); code != 0 {
		return &evidence.NativeCode{Domain: "hresult", Code: code}
	}
	return evidence.Code(err, "win32")
}

func underlyingCOMCode(err error) uint32 {
	var com *ole.OleError
	if !errors.As(err, &com) {
		return 0
	}
	if exception, ok := com.SubError().(interface{ SCODE() uint32 }); ok && exception.SCODE() != 0 {
		return exception.SCODE()
	}
	return uint32(com.Code())
}

func scanEnvironment(_ context.Context, _ scan.Input) scan.Result {
	windowsDir, werr := windows.GetWindowsDirectory()
	systemDir, serr := windows.GetSystemDirectory()
	var names []string
	for _, entry := range os.Environ() {
		if name, _, ok := strings.Cut(entry, "="); ok && name != "" {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	paths := filepath.SplitList(os.Getenv("PATH"))
	return inventory(map[string]any{"windows_directory": windowsDir, "system_directory": systemDir,
		"environment_variable_names": names[:min(len(names), inventoryLimit)], "path_entries": paths[:min(len(paths), 256)]},
		fmt.Sprintf("%d environment variable names and %d PATH entries", len(names), len(paths)), errors.Join(werr, serr))
}

type applicationInfo struct {
	productCode string
	Name        string `json:"name"`
	Version     string `json:"version,omitempty"`
	Publisher   string `json:"publisher,omitempty"`
	Scope       string `json:"scope"`
}

func scanSoftware(ctx context.Context, input scan.Input) scan.Result {
	const uninstall = `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`
	var apps []applicationInfo
	var failure error
	for _, view := range registryViews() {
		key, err := registry.OpenKey(view.root, uninstall, registry.ENUMERATE_SUB_KEYS|view.access)
		if errors.Is(err, registry.ErrNotExist) {
			continue
		}
		if err != nil {
			failure = errors.Join(failure, windowsInventoryError(err))
			continue
		}
		names, err := key.ReadSubKeyNames(inventoryLimit + 1)
		key.Close()
		if err != nil && !errors.Is(err, io.EOF) {
			failure = errors.Join(failure, err)
		}
		for _, name := range names {
			if ctx.Err() != nil {
				return inventory(apps, "Installed application inventory interrupted", ctx.Err())
			}
			if len(apps) == inventoryLimit {
				return inventory(apps, "Installed applications limited to 1024 records", control.ErrUnsupported)
			}
			k, err := registry.OpenKey(view.root, uninstall+`\`+name, registry.QUERY_VALUE|view.access)
			if err != nil {
				failure = errors.Join(failure, windowsInventoryError(err))
				continue
			}
			display, _, _ := k.GetStringValue("DisplayName")
			version, _, _ := k.GetStringValue("DisplayVersion")
			publisher, _, _ := k.GetStringValue("Publisher")
			var productCode string
			if input.Extended {
				if installed, _, _ := k.GetIntegerValue("WindowsInstaller"); installed == 1 {
					productCode = safeGUID(name)
				}
			}
			k.Close()
			if display != "" {
				apps = append(apps, applicationInfo{productCode: productCode, Name: display, Version: version, Publisher: publisher, Scope: view.name})
			}
		}
	}
	return inventory(apps, fmt.Sprintf("%d installed application registrations", len(apps)), failure)
}

type registryView struct {
	root   registry.Key
	access uint32
	name   string
}

func registryViews() []registryView {
	return []registryView{{registry.CURRENT_USER, 0, "current user"},
		{registry.LOCAL_MACHINE, registry.WOW64_64KEY, "machine (64-bit)"},
		{registry.LOCAL_MACHINE, registry.WOW64_32KEY, "machine (32-bit)"}}
}

func readWMI[T any](ctx context.Context, r *core.Registry, query, namespace string) ([]T, error) {
	return core.RunNative(ctx, r, core.NativeWMI, 4*time.Second, func(_ context.Context) ([]T, error) {
		var rows []T
		if namespace != "" {
			err := wmi.QueryNamespace(query, &rows, namespace)
			return rows, err
		}
		err := wmi.Query(query, &rows)
		return rows, err
	})
}

func (a *App) scanDevices(ctx context.Context, _ scan.Input) scan.Result {
	type device struct {
		Name, PNPClass, Manufacturer, DeviceID string
		ConfigManagerErrorCode                 uint32
	}
	devices, err := readWMI[device](ctx, a.Registry(), "SELECT Name, PNPClass, Manufacturer, DeviceID, ConfigManagerErrorCode FROM Win32_PnPEntity", "")
	return inventory(devices[:min(len(devices), inventoryLimit)], fmt.Sprintf("%d Plug and Play devices", len(devices)), windowsInventoryError(err))
}

func (a *App) scanDeviceDrivers(ctx context.Context, _ scan.Input) scan.Result {
	type driver struct {
		DeviceName, DeviceID, DriverProviderName, DriverVersion, InfName, Signer string
		IsSigned                                                                 *bool
	}
	drivers, err := readWMI[driver](ctx, a.Registry(), "SELECT DeviceName, DeviceID, DriverProviderName, DriverVersion, InfName, Signer, IsSigned FROM Win32_PnPSignedDriver", "")
	return inventory(drivers[:min(len(drivers), inventoryLimit)], fmt.Sprintf("%d Plug and Play driver associations", len(drivers)), windowsInventoryError(err))
}

type diskCounters struct {
	Name                                                              string
	CurrentDiskQueueLength, DiskReadBytesPersec, DiskWriteBytesPersec uint64
}

func (a *App) collectDiskCounters(ctx context.Context) ([]diskCounters, error) {
	disks, err := readWMI[diskCounters](ctx, a.Registry(), "SELECT Name, CurrentDiskQueueLength, DiskReadBytesPersec, DiskWriteBytesPersec FROM Win32_PerfFormattedData_PerfDisk_PhysicalDisk", "")
	if len(disks) == 0 && err == nil {
		err = fmt.Errorf("%w: no disk performance counters", control.ErrUnsupported)
	}
	return disks[:min(len(disks), 256)], windowsInventoryError(err)
}

func (a *App) scanWMI(ctx context.Context, _ scan.Input) scan.Result {
	type binding struct{ Filter, Consumer string }
	bindings, err := readWMI[binding](ctx, a.Registry(), "SELECT Filter, Consumer FROM __FilterToConsumerBinding", `root\subscription`)
	return inventory(bindings[:min(len(bindings), inventoryLimit)], fmt.Sprintf("%d visible permanent event bindings", len(bindings)), windowsInventoryError(err))
}

type driveStatus struct {
	Volume string `json:"volume"`
	Dirty  *bool  `json:"dirty"`
	Error  string `json:"error,omitempty"`
}

func (a *App) scanFilesystem(ctx context.Context, input scan.Input) scan.Result {
	if input.Extended {
		return a.scanNativeFilesystem(ctx)
	}
	type volume struct {
		DeviceID    string
		VolumeDirty *bool
	}
	volumes, err := readWMI[volume](ctx, a.Registry(), "SELECT DeviceID, VolumeDirty FROM Win32_LogicalDisk WHERE DriveType = 3", "")
	if err != nil {
		return inventory(nil, "Drive status unavailable", windowsInventoryError(err))
	}
	var drives []driveStatus
	var missing int
	dirty := false
	for _, v := range volumes[:min(len(volumes), 26)] {
		status := driveStatus{Volume: v.DeviceID, Dirty: v.VolumeDirty}
		if v.VolumeDirty == nil {
			status.Error = "Windows did not report the volume dirty bit"
			missing++
		} else {
			dirty = dirty || *v.VolumeDirty
		}
		drives = append(drives, status)
	}
	result := inventory(drives, fmt.Sprintf("%d of %d fixed volumes reported status", len(drives)-missing, len(drives)), ctx.Err())
	if missing > 0 && result.Status == scan.Info {
		result.Status = scan.Unavailable
	}
	if dirty {
		if result.Status == scan.Info {
			result.Status = scan.Warning
		}
		result.Recommendation = "Review volumes marked dirty and verify recent storage errors."
	}
	return result
}

func systemUtility(ctx context.Context, name string, args []string, limit int) ([]byte, error) {
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return nil, err
	}
	command := exec.CommandContext(ctx, filepath.Join(system, name), args...)
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	output, _, err := localexec.Output(command, limit)
	var exit *exec.ExitError
	if errors.As(err, &exit) && (exit.ExitCode() == 5 || exit.ExitCode() == 740) {
		err = errors.Join(control.ErrPermission, err)
	}
	if ctx.Err() != nil {
		err = errors.Join(err, ctx.Err())
	}
	return output, windowsInventoryError(err)
}

type eventHeader struct {
	System struct {
		Provider struct {
			Name string `xml:"Name,attr"`
		}
		EventID     uint32
		Level       int
		TimeCreated struct {
			Time string `xml:"SystemTime,attr"`
		}
		Channel string
	}
}

func scanEventsUtility(ctx context.Context, window evidence.EventWindow) scan.Result {
	var entries []eventHeader
	var failure error
	for _, channel := range []string{"System", "Application"} {
		raw, err := systemUtility(ctx, "wevtutil.exe", []string{"qe", channel,
			"/q:" + eventXPath(channel, window), "/rd:true", "/c:30", "/f:xml", "/e:Events", "/uni:true"}, 2<<20)
		decoder := xml.NewDecoder(bytes.NewReader(decodeWindowsOutput(raw)))
		decoder.CharsetReader = decodedXMLCharset
		for {
			token, readErr := decoder.Token()
			if readErr != nil {
				if !errors.Is(readErr, io.EOF) {
					failure = errors.Join(failure, readErr)
				}
				break
			}
			if start, ok := token.(xml.StartElement); ok && start.Name.Local == "Event" {
				var event eventHeader
				if readErr := decoder.DecodeElement(&event, &start); readErr != nil {
					failure = errors.Join(failure, readErr)
					break
				}
				entries = append(entries, event)
			}
		}
		failure = errors.Join(failure, err)
		if len(entries) != 0 {
			checkpoint := append([]eventHeader(nil), entries...)
			scan.Publish(ctx, inventory(checkpoint, fmt.Sprintf("%d recent error or critical events preserved", len(checkpoint)), failure))
		}
	}
	r := inventory(entries, fmt.Sprintf("%d recent error or critical events", len(entries)), failure)
	if r.Status == scan.Info && len(entries) != 0 {
		r.Status = scan.Warning
	}
	return r
}

func integrityCommand(id string) func(context.Context, scan.Input) scan.Result {
	return func(ctx context.Context, _ scan.Input) scan.Result {
		if !windows.GetCurrentProcessToken().IsElevated() {
			return inventory(nil, "Verification requires an elevated Windows session", control.ErrPermission)
		}
		program := "Dism.exe"
		args := []string{"/Online", "/Cleanup-Image", "/CheckHealth", "/English"}
		switch id {
		case "dism-scan":
			args[2] = "/ScanHealth"
		case "sfc":
			program, args = "sfc.exe", []string{"/verifyonly"}
		}
		raw, err := systemUtility(ctx, program, args, 64<<10)
		output := strings.ToValidUTF8(string(decodeWindowsOutput(raw)), "�")
		r := inventory(nil, program+" verification finished", err)
		if err != nil {
			r.Summary = program + " could not complete verification"
		}
		if output != "" {
			r.Evidence = []scan.Evidence{{Source: program, Value: output, Sensitive: true}}
		}
		if err == nil && id != "sfc" {
			normalized := strings.ToLower(output)
			switch {
			case strings.Contains(normalized, "no component store corruption detected"):
				r.Status, r.Summary = scan.Pass, "DISM reported no component store corruption"
			case strings.Contains(normalized, "component store is repairable"), strings.Contains(normalized, "component store cannot be repaired"):
				r.Status, r.Summary = scan.Warning, "DISM reported component store corruption"
				r.Recommendation = "Review the Windows servicing logs with your administrator."
			default:
				r.Status, r.Summary = scan.Unavailable, "DISM completed without a recognized health result"
			}
		}
		return r
	}
}
