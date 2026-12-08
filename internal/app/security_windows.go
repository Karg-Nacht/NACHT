// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"nacht/internal/control"
	"nacht/internal/core"
	"nacht/internal/evidence"
	"nacht/internal/processes"
	"nacht/internal/scan"
	"nacht/internal/security"
)

type fileInspectionCacheKey struct{}
type strictInspectionKey struct{}

func (a *App) securityInventory(ctx context.Context, values []security.Object, label string, err error, family core.NativeFamily) scan.Result {
	missing := 0
	var inspectionIssue evidence.Reason
	seen := map[string]bool{}
	cache, ok := ctx.Value(fileInspectionCacheKey{}).(*security.FileCache)
	if !ok {
		cache = &security.FileCache{}
	}
	budget := int64(256 << 20)
	strict, _ := ctx.Value(strictInspectionKey{}).(bool)
	for i := range values {
		if ctx.Err() != nil {
			err = errors.Join(err, ctx.Err())
			break
		}
		o := &values[i]
		if o.Path == "" {
			if o.State == "Shortcut target unavailable" {
				missing++
			}
			continue
		}
		key := strings.ToLower(filepath.Clean(o.Path))
		if !seen[key] && len(seen) == security.InspectionPathLimit {
			missing++
			continue
		}
		seen[key] = true
		var hash int64
		if a.Settings.Security.Hash && (o.Category != "driver" || !strings.EqualFold(o.State, "Stopped")) {
			hash = min(budget, int64(a.Settings.Security.MaxHashMiB)<<20)
		}
		path, temporary := o.Path, a.Settings.Security.TemporaryPaths
		if strict && hash > 0 {
			hash = min(hash, 64<<20)
		}
		type inspection struct {
			file   security.File
			hashed int64
		}
		result, inspectErr := core.RunNative(ctx, a.Registry(), family, 2*time.Second, func(work context.Context) (inspection, error) {
			inspect := cache.Inspect
			if strict {
				inspect = cache.InspectIdentified
			}
			file, bytes := inspect(work, path, hash, temporary)
			if strict && !a.Settings.Security.Hash {
				file.HashIssue = evidence.Disabled
			}
			return inspection{file, bytes}, nil
		})
		if inspectErr != nil {
			result.file.Signature = "unavailable"
			result.file.Restriction = inspectErr.Error()
			inspectionIssue = windowsMissing(inspectErr)
			result.file.Issue = inspectionIssue
			if strict {
				result.hashed = hash
			} // Timed-out work may have started reading.
		}
		budget -= result.hashed
		o.File = &result.file
		if strict {
			o.InspectionAt = time.Now().UTC()
		}
		if o.File.Exists == nil || *o.File.Exists && o.File.Signature == "unavailable" {
			missing++
		}
	}
	result := inventory(values, fmt.Sprintf("%d %s", len(values), label), windowsInventoryError(err))
	if a.Settings.Security.Enabled {
		result.Findings = security.Evaluate(values, time.Now().UTC())
	}
	if missing > 0 {
		if result.Missing == "" {
			result.Missing = evidence.Partial
			if inspectionIssue.Valid() {
				result.Missing = inspectionIssue
			}
		}
		result.Evidence = append(result.Evidence, scan.Evidence{Source: "executable inventory",
			Value: fmt.Sprintf("File or signature metadata unavailable for %d targets", missing)})
		if result.Status == scan.Info {
			result.Status = scan.Unavailable
		}
	}
	if result.Status == scan.Info && len(result.Findings) != 0 {
		result.Status = scan.Warning
	}
	return result
}

func (a *App) scanSecurityProcesses(ctx context.Context, _ scan.Input) scan.Result {
	if !a.Settings.Security.Enabled {
		return inventory(nil, "Security review is disabled", control.ErrUnsupported)
	}
	entries, err := a.Processes(ctx, false)
	listeners := map[string]bool{}
	connections := map[string]int{}
	owners := map[int32]evidence.ProcessIdentity{}
	if a.Settings.Security.NetworkContext {
		if setupErr := a.registerWaveProviders(); setupErr != nil {
			err = errors.Join(err, setupErr)
		} else {
			endpoints := a.waveEndpoints(ctx)
			err = errors.Join(err, endpoints.err)
			if endpoints.windows != nil {
				for _, row := range endpoints.windows.Rows {
					if row.Status != evidence.Linked {
						continue
					}
					owners[int32(row.PID)] = *row.Process
					connections[row.Process.ID]++
					listeners[row.Process.ID] = listeners[row.Process.ID] || row.State == "LISTEN"
				}
			}
		}
	}
	boot, _ := processes.BootIdentifier()
	values := []security.Object{}
	unavailable := 0
	for _, entry := range entries[:min(len(entries), inventoryLimit)] {
		if ctx.Err() != nil {
			break
		}
		o := security.Object{ID: fmt.Sprintf("%d", entry.PID), Name: entry.Name, Category: "process",
			Source: "process table", PID: entry.PID, Started: entry.Started, Owner: entry.Owner}
		if entry.Started != nil && entry.PID > 0 {
			path, parent, identity := processes.InspectExecutable(ctx, uint32(entry.PID), *entry.Started, boot)
			o.Path, o.ParentPID, o.Identity = path, parent, identity
			if identity != nil && owners[o.PID] == *identity {
				o.Connections, o.Listener = connections[identity.ID], listeners[identity.ID]
			}
			if o.Path != "" {
				o.ID = o.Path
			}
		}
		if o.Path == "" {
			unavailable++
		}
		values = append(values, o)
	}
	result := a.securityInventory(ctx, values, "visible processes", err, core.NativeTrust)
	if unavailable != 0 || len(entries) > inventoryLimit {
		if result.Missing == "" {
			result.Missing = evidence.Partial
		}
		result.Evidence = append(result.Evidence, scan.Evidence{Source: "process identity",
			Value: fmt.Sprintf("Executable identity unavailable for %d visible processes; collection limit %d", unavailable, inventoryLimit)})
		if result.Status == scan.Info {
			result.Status = scan.Unavailable
		}
	}
	return result
}

func (a *App) scanSecurityPolicy(ctx context.Context, _ scan.Input) scan.Result {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System`, registry.QUERY_VALUE)
	if err != nil {
		return inventory(nil, "Local UAC policy unavailable", windowsInventoryError(err))
	}
	defer key.Close()
	var values []security.Object
	var failure error
	for _, name := range []string{"EnableLUA", "ConsentPromptBehaviorAdmin", "PromptOnSecureDesktop"} {
		value, _, err := key.GetIntegerValue(name)
		if err != nil {
			failure = errors.Join(failure, fmt.Errorf("%s: %w", name, windowsInventoryError(err)))
			continue
		}
		values = append(values, security.Object{ID: name, Name: name, Category: "configuration", Source: "Windows local policy", ConfigValue: &value})
	}
	return a.securityInventory(ctx, values, "UAC policy values", failure, core.NativeTrust)
}

func commandTarget(command string) (string, string) {
	command = strings.TrimSpace(command)
	if command == "" {
		return "", ""
	}
	if command[0] == '"' {
		if end := strings.IndexByte(command[1:], '"'); end >= 0 {
			return normalizeTarget(command[1 : end+1]), strings.TrimSpace(command[end+2:])
		}
		return "", ""
	}
	for i, char := range command {
		if char != ' ' && char != '\t' {
			continue
		}
		if security.IsPEPath(command[:i]) {
			return normalizeTarget(command[:i]), strings.TrimSpace(command[i:])
		}
	}
	return normalizeTarget(command), ""
}

func explicitCommandTarget(command, path string) bool {
	command = strings.TrimSpace(command)
	if command == "" || path == "" {
		return false
	}
	if command[0] == '"' {
		return true
	}
	first, _, _ := strings.Cut(strings.ReplaceAll(command, "\t", " "), " ")
	return security.IsPEPath(first) && strings.EqualFold(normalizeTarget(first), path)
}

func normalizeTarget(path string) string {
	path = strings.Trim(strings.TrimSpace(path), "\"")
	if path == "" {
		return ""
	}
	if expanded, err := registry.ExpandString(path); err == nil {
		path = expanded
	}
	system, _ := windows.GetWindowsDirectory()
	if system == "" {
		return path
	}
	switch {
	case strings.HasPrefix(strings.ToLower(path), `\systemroot\`):
		return filepath.Join(system, path[len(`\SystemRoot\`):])
	case strings.HasPrefix(strings.ToLower(path), `system32\`):
		return filepath.Join(system, path)
	case strings.HasPrefix(path, `\??\`) && len(path) >= 7 && path[5] == ':':
		return path[4:]
	default:
		return path
	}
}

func (a *App) scanStartupEntries(ctx context.Context, _ scan.Input) scan.Result {
	var values []security.Object
	var failure error
	for _, view := range registryViews() {
		for _, kind := range []string{"Run", "RunOnce"} {
			root := `SOFTWARE\Microsoft\Windows\CurrentVersion\` + kind
			records, err := startupKey(ctx, view, root, kind)
			values = append(values, records...)
			failure = errors.Join(failure, err)
		}
	}
	for _, folder := range []struct {
		id    *windows.KNOWNFOLDERID
		scope string
	}{
		{windows.FOLDERID_Startup, "current user"}, {windows.FOLDERID_CommonStartup, "machine"},
	} {
		path, err := windows.KnownFolderPath(folder.id, windows.KF_FLAG_DONT_VERIFY)
		if err != nil {
			failure = errors.Join(failure, windowsInventoryError(err))
			continue
		}
		records, err := a.startupFolder(ctx, path, folder.scope)
		values = append(values, records...)
		failure = errors.Join(failure, err)
	}
	return a.securityInventory(ctx, values[:min(len(values), inventoryLimit)], "startup entries", failure, core.NativeTrust)
}

func startupKey(ctx context.Context, view registryView, path, kind string) ([]security.Object, error) {
	key, err := registry.OpenKey(view.root, path, registry.QUERY_VALUE|view.access)
	if errors.Is(err, registry.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, windowsInventoryError(err)
	}
	defer key.Close()
	names, err := key.ReadValueNames(256)
	if errors.Is(err, io.EOF) {
		err = nil
	}
	var values []security.Object
	for _, name := range names {
		if ctx.Err() != nil {
			return values, ctx.Err()
		}
		value, _, e := key.GetStringValue(name)
		if e != nil {
			err = errors.Join(err, windowsInventoryError(e))
			continue
		}
		target, args := commandTarget(value)
		entry := security.Object{ID: name, Name: name, Category: "startup",
			Source: view.name + " " + kind, Path: target, Arguments: args,
			ExplicitTarget: explicitCommandTarget(value, target)}
		if enabled := startupApproved(view, kind, name); enabled != nil {
			entry.Enabled = enabled
		}
		values = append(values, entry)
	}
	return values, err
}

func startupApproved(view registryView, kind, name string) *bool {
	if kind == "RunOnce" {
		return nil
	}
	if kind == "Run" && view.access == registry.WOW64_32KEY {
		kind = "Run32"
	}
	key, err := registry.OpenKey(view.root, `SOFTWARE\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\`+kind, registry.QUERY_VALUE|view.access)
	if err != nil {
		return nil
	}
	defer key.Close()
	data, _, err := key.GetBinaryValue(name)
	if err != nil || len(data) != 12 || data[0] != 2 && data[0] != 3 {
		return nil
	}
	value := data[0] == 2
	return &value
}

func (a *App) startupFolder(ctx context.Context, path, scope string) ([]security.Object, error) {
	if !security.LocalPath(path) {
		return nil, control.ErrUnsupported
	}
	dir, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, windowsInventoryError(err)
	}
	defer dir.Close()
	entries, err := dir.ReadDir(256)
	if errors.Is(err, io.EOF) {
		err = nil
	}
	view := registryView{root: registry.CURRENT_USER}
	if scope == "machine" {
		view.root = registry.LOCAL_MACHINE
	}
	var values []security.Object
	for _, e := range entries {
		if ctx.Err() != nil {
			return values, ctx.Err()
		}
		if e.IsDir() || strings.EqualFold(e.Name(), "desktop.ini") {
			continue
		}
		full := filepath.Join(path, e.Name())
		entry := security.Object{ID: e.Name(), Name: e.Name(), Category: "startup",
			Source: scope + " startup folder", Path: full, Enabled: startupApproved(view, "StartupFolder", e.Name()),
			ExplicitTarget: security.IsPEPath(full)}
		if strings.EqualFold(filepath.Ext(full), ".lnk") {
			entry.Path, entry.Arguments = a.readShortcut(ctx, full)
			entry.ExplicitTarget = entry.Path != ""
			if entry.Path == "" {
				entry.State = "Shortcut target unavailable"
			}
		}
		values = append(values, entry)
	}
	return values, err
}

type windowsServiceRecord struct {
	Name, DisplayName, State, StartMode, PathName, StartName string
	ProcessId                                                uint32
}

func (a *App) scanServices(ctx context.Context, input scan.Input) scan.Result {
	var values []security.Object
	var failure error
	services, scmErr := a.Services(ctx)
	if scmErr != nil {
		failure = errors.Join(failure, scmErr)
	}
	for _, class := range []string{"Win32_Service", "Win32_SystemDriver"} {
		var rows []windowsServiceRecord
		category, fields := "startup", "Name, DisplayName, State, StartMode, PathName, StartName, ProcessId"
		var err error
		if class == "Win32_SystemDriver" {
			category, fields = "driver", "Name, DisplayName, State, StartMode, PathName, StartName"
			type driver struct{ Name, DisplayName, State, StartMode, PathName, StartName string }
			drivers, driverErr := readWMI[driver](ctx, a.Registry(), "SELECT "+fields+" FROM "+class, "")
			err = driverErr
			for _, d := range drivers {
				rows = append(rows, windowsServiceRecord{d.Name, d.DisplayName, d.State, d.StartMode, d.PathName, d.StartName, 0})
			}
		} else {
			rows, err = readWMI[windowsServiceRecord](ctx, a.Registry(), "SELECT "+fields+" FROM "+class, "")
		}
		failure = errors.Join(failure, windowsInventoryError(err))
		fallback := map[string]bool{}
		if class == "Win32_Service" && err != nil {
			found := map[string]bool{}
			for _, row := range rows {
				found[strings.ToLower(row.Name)] = true
			}
			for _, service := range services {
				if !found[strings.ToLower(service.Name)] {
					rows = append(rows, windowsServiceRecord{Name: service.Name, DisplayName: service.DisplayName, State: service.Status, ProcessId: service.PID})
					fallback[service.Name] = true
				}
			}
			// Preserve the WMI result, then fill only the same SCM service identities.
			if len(fallback) > 0 && !input.Extended {
				cfg, scmConfigErr := core.RunNative(ctx, a.Registry(), core.NativeAutomation, time.Second,
					func(work context.Context) (map[string]scmConfiguration, error) { return fallbackSCM(work, fallback) })
				failure = errors.Join(failure, windowsInventoryError(scmConfigErr))
				for i := range rows {
					if item, ok := cfg[rows[i].Name]; ok {
						rows[i].PathName, rows[i].StartMode = item.binary, item.start
					}
				}
			}
		}
		for _, svc := range rows {
			if len(values) >= 2*inventoryLimit {
				failure = errors.Join(failure, fmt.Errorf("%w: service and driver inventory limit reached", control.ErrUnsupported))
				break
			}
			path, args := commandTarget(svc.PathName)
			name := svc.DisplayName
			if name == "" {
				name = svc.Name
			}
			o := security.Object{ID: svc.Name, Name: name, Source: class, Category: category, State: svc.State + " / " + svc.StartMode,
				Path: path, Arguments: args, Owner: svc.StartName, PID: int32(svc.ProcessId),
				ExplicitTarget: explicitCommandTarget(svc.PathName, path), ServiceConfig: svc.StartMode}
			if fallback[svc.Name] && svc.StartMode != "" {
				o.Source = "SCM"
				o.Arguments = ""
				if strings.EqualFold(filepath.Base(o.Path), "svchost.exe") {
					o.Path = ""
				}
			}
			switch strings.ToLower(svc.StartMode) {
			case "auto", "automatic", "delayed_automatic", "boot", "system":
				enabled := true
				o.Enabled = &enabled
			case "disabled", "manual":
				enabled := false
				o.Enabled = &enabled
			}
			values = append(values, o)
		}
	}
	return a.securityInventory(ctx, values, "services and drivers", failure, core.NativeServiceTrust)
}
