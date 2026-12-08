// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"context"
	"encoding/xml"
	"io"
	"maps"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"nacht/internal/core"
	"nacht/internal/evidence"
	"nacht/internal/intelligence"
	"nacht/internal/scan"
	"nacht/internal/security"
)

const (
	maxPackageMetadata = 24
	maxPackageTargets  = 512
	maxManifestBytes   = 1 << 20
)

type packageDeclarations struct {
	byPath map[string][]packageDeclaration
	err    error
}

type packageDeclaration struct {
	path       string
	provenance intelligence.PackageProvenance
}

func matchInstalledExecutables(ctx context.Context, registry *core.Registry, record scan.Record) (map[intelligence.PackageFile]intelligence.PackageMatch, evidence.Reason) {
	var mu sync.Mutex
	partial := map[intelligence.PackageFile]intelligence.PackageMatch{}
	_, err := core.RunNative(ctx, registry, core.NativePackageMetadata, 2*time.Second, func(work context.Context) (struct{}, error) {
		collectInstalledMatches(work, record, func(key intelligence.PackageFile, result intelligence.PackageMatch) {
			mu.Lock()
			partial[key] = result
			mu.Unlock()
		})
		return struct{}{}, work.Err()
	})
	mu.Lock()
	defer mu.Unlock()
	return maps.Clone(partial), diagnosticMissing(err)
}

func collectInstalledMatches(ctx context.Context, record scan.Record, publish func(intelligence.PackageFile, intelligence.PackageMatch)) {
	roots := map[string][]*evidence.InstalledPackage{}
	available := map[string]bool{}
	if record.Extended != nil && record.Extended.Windows != nil {
		for _, ds := range record.Extended.Windows.Diagnostics {
			if ds.Provider != "PV21-msi" && ds.Provider != "PV21-msix" {
				continue
			}
			available[ds.Provider] = ds.Complete
			for _, row := range ds.Rows {
				if pkg := row.Package; pkg != nil {
					available[ds.Provider] = true
					if security.LocalPath(pkg.Root) {
						key := strings.ToLower(filepath.Clean(pkg.Root))
						roots[key] = append(roots[key], pkg)
					}
				}
			}
		}
	}
	cache := map[*evidence.InstalledPackage]packageDeclarations{}
	read := func(pkg *evidence.InstalledPackage) packageDeclarations {
		if val, ok := cache[pkg]; ok {
			return val
		}
		if len(cache) == maxPackageMetadata {
			return packageDeclarations{err: evidence.Budget}
		}
		var val packageDeclarations
		if pkg.Kind == "MSIX" {
			val = readMSIXDeclarations(ctx, pkg)
		} else {
			val = readMSIDeclarations(ctx, pkg)
		}
		cache[pkg] = val
		return val
	}
	seen := map[intelligence.PackageFile]bool{}
	for _, check := range record.Checks {
		items, ok := check.Data.([]security.Object)
		if !ok {
			continue
		}
		for _, item := range items {
			if item.Path == "" {
				continue
			}
			if len(seen) >= maxPackageTargets || ctx.Err() != nil {
				return
			}
			key := intelligence.PackageFileKey(item.Path, item.File)
			if seen[key] {
				continue
			}
			seen[key] = true
			publish(key, resolveInstalledExecutable(ctx, item, key.Path, roots, read, available["PV21-msi"] && available["PV21-msix"]))
		}
	}
}

func resolveInstalledExecutable(ctx context.Context, item security.Object, path string, roots map[string][]*evidence.InstalledPackage,
	read func(*evidence.InstalledPackage) packageDeclarations, complete bool) intelligence.PackageMatch {
	if err := ctx.Err(); err != nil {
		return intelligence.PackageMatch{State: "UNAVAILABLE", Reason: evidence.FromError(err)}
	}
	if item.File == nil || item.File.LocalIdentity == "" || item.File.LocalChanged == 0 || !filepath.IsAbs(path) {
		reason := evidence.WindowInsufficient
		if item.File != nil && item.File.Issue.Valid() {
			reason = item.File.Issue
		}
		return intelligence.PackageMatch{State: "UNAVAILABLE", Reason: reason}
	}
	var result intelligence.PackageMatch
	groups := map[[3]string]bool{}
	for dir := filepath.Dir(path); ; dir = filepath.Dir(dir) {
		for _, pkg := range roots[dir] {
			data := read(pkg)
			if data.err != nil && result.Reason == "" {
				result.Reason = diagnosticMissing(data.err)
			}
			for _, declared := range data.byPath[path] {
				if len(result.Candidates) >= 24 {
					result.Reason = evidence.Budget
					break
				}
				if err := security.VerifyIdentifiedFile(ctx, declared.path, item.File); err != nil {
					if !result.Reason.Valid() {
						result.Reason = diagnosticMissing(err)
					}
					continue
				}
				match := declared.provenance
				result.Candidates = append(result.Candidates, match)
				groups[[3]string{match.Technology, match.Package, match.Context}] = true
			}
		}
		if filepath.Dir(dir) == dir {
			break
		}
	}
	if len(groups) != 0 {
		if err := security.VerifyIdentifiedFile(ctx, item.Path, item.File); err != nil {
			return intelligence.PackageMatch{State: "UNAVAILABLE", Reason: diagnosticMissing(err)}
		}
	}
	switch {
	case len(groups) > 1:
		result.State = "AMBIGUOUS"
	case result.Reason.Valid():
		result.State = "UNAVAILABLE"
	case len(groups) == 1:
		result.State = "MATCHED"
	case !complete:
		result.State, result.Reason = "UNAVAILABLE", evidence.Partial
	default:
		result.State = "UNMATCHED"
	}
	return result
}

type appPackageManifest struct {
	XMLName      xml.Name
	Registration []struct {
		Name      string `xml:"Name,attr"`
		Publisher string `xml:"Publisher,attr"`
		Version   string `xml:"Version,attr"`
	} `xml:"Identity"`
	Applications []struct {
		ID         string `xml:"Id,attr"`
		Executable string `xml:"Executable,attr"`
	} `xml:"Applications>Application"`
}

func readMSIXDeclarations(ctx context.Context, pkg *evidence.InstalledPackage) packageDeclarations {
	f, err := security.OpenIdentifiedLocalFile(ctx, filepath.Join(pkg.Root, "AppxManifest.xml"))
	if err != nil {
		return packageDeclarations{err: err}
	}
	defer f.Close()
	return parseMSIXDeclarations(f, pkg)
}

func parseMSIXDeclarations(r io.Reader, pkg *evidence.InstalledPackage) packageDeclarations {
	data, err := io.ReadAll(io.LimitReader(r, maxManifestBytes+1))
	if err != nil {
		return packageDeclarations{err: err}
	}
	if len(data) > maxManifestBytes {
		return packageDeclarations{err: evidence.Budget}
	}
	var manifest appPackageManifest
	if err := xml.Unmarshal(data, &manifest); err != nil || manifest.XMLName.Local != "Package" || len(manifest.Registration) != 1 ||
		!strings.HasPrefix(manifest.XMLName.Space, "http://schemas.microsoft.com/appx/") ||
		pkg.Name == "" || pkg.Publisher == "" || pkg.Version == "" || pkg.Family == "" ||
		manifest.Registration[0].Name != pkg.Name || manifest.Registration[0].Publisher != pkg.Publisher || manifest.Registration[0].Version != pkg.Version {
		return packageDeclarations{err: evidence.Malformed}
	}
	out := packageDeclarations{byPath: map[string][]packageDeclaration{}}
	for i, app := range manifest.Applications {
		if i >= 128 {
			out.err = evidence.Budget
			break
		}
		if app.Executable == "" {
			continue
		}
		if app.ID == "" || len(app.ID) > 80 || !filepath.IsLocal(app.Executable) ||
			strings.ContainsAny(app.Executable, ":*?%\x00") || !strings.EqualFold(filepath.Ext(app.Executable), ".exe") {
			out.err = evidence.Unsupported
			continue
		}
		path := filepath.Join(pkg.Root, app.Executable)
		key := strings.ToLower(path)
		out.byPath[key] = append(out.byPath[key], packageDeclaration{path, intelligence.PackageProvenance{Technology: "MSIX",
			Package: pkg.ID, Family: pkg.Family, Context: "current_user", Entry: safeFact(app.ID, 80), Source: "WinRT package identity and AppxManifest.xml Application"}})
	}
	return out
}

func readMSIDeclarations(ctx context.Context, pkg *evidence.InstalledPackage) (out packageDeclarations) {
	if !strings.EqualFold(filepath.Ext(pkg.Cache), ".msi") || pkg.Context != 4 && pkg.SID == "" {
		return packageDeclarations{err: evidence.SourceAbsent}
	}
	f, err := security.OpenIdentifiedLocalFile(ctx, pkg.Cache)
	if err != nil {
		return packageDeclarations{err: err}
	}
	defer f.Close()
	open := diagnosticMSI.NewProc("MsiOpenDatabaseW")
	closeHandle := diagnosticMSI.NewProc("MsiCloseHandle")
	openView := diagnosticMSI.NewProc("MsiDatabaseOpenViewW")
	execute := diagnosticMSI.NewProc("MsiViewExecute")
	fetch := diagnosticMSI.NewProc("MsiViewFetch")
	get := diagnosticMSI.NewProc("MsiRecordGetStringW")
	installedPath := diagnosticMSI.NewProc("MsiGetComponentPathExW")
	for _, proc := range []*windows.LazyProc{open, closeHandle, openView, execute, fetch, get, installedPath} {
		if proc.Find() != nil {
			return packageDeclarations{err: evidence.Unsupported}
		}
	}
	// Windows Installer requires each query handle to be closed by its creator.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	closeMSI := func(handle uint32) {
		if code, _, _ := closeHandle.Call(uintptr(handle)); code != 0 && out.err == nil {
			out.err = msiCode(code)
		}
	}
	var database, view uint32
	path := windows.StringToUTF16Ptr(f.Name())
	if code, _, _ := open.Call(uintptr(unsafe.Pointer(path)), 0, uintptr(unsafe.Pointer(&database))); code != 0 {
		return packageDeclarations{err: msiCode(code)}
	}
	defer closeMSI(database)
	statement := windows.StringToUTF16Ptr("SELECT `Component`.`ComponentId`, `File`.`FileName` FROM `Component`, `File` WHERE `Component`.`KeyPath` = `File`.`File` AND `Component`.`Component` = `File`.`Component_`")
	if code, _, _ := openView.Call(uintptr(database), uintptr(unsafe.Pointer(statement)), uintptr(unsafe.Pointer(&view))); code != 0 {
		return packageDeclarations{err: msiCode(code)}
	}
	defer closeMSI(view)
	if code, _, _ := execute.Call(uintptr(view), 0); code != 0 {
		return packageDeclarations{err: msiCode(code)}
	}
	out = packageDeclarations{byPath: map[string][]packageDeclaration{}}
	product := windows.StringToUTF16Ptr(pkg.ID)
	var sid *uint16
	if pkg.Context != 4 {
		sid = windows.StringToUTF16Ptr(pkg.SID)
	}
	for i := 0; i < 2048; i++ {
		if err := ctx.Err(); err != nil {
			out.err = err
			return out
		}
		var row uint32
		code, _, _ := fetch.Call(uintptr(view), uintptr(unsafe.Pointer(&row)))
		if code == uintptr(windows.ERROR_NO_MORE_ITEMS) {
			return out
		}
		if code != 0 {
			out.err = msiCode(code)
			return out
		}
		var id [39]uint16
		var leaf [260]uint16
		idLen, leafLen := uint32(len(id)), uint32(len(leaf))
		a, _, _ := get.Call(uintptr(row), 1, uintptr(unsafe.Pointer(&id[0])), uintptr(unsafe.Pointer(&idLen)))
		b, _, _ := get.Call(uintptr(row), 2, uintptr(unsafe.Pointer(&leaf[0])), uintptr(unsafe.Pointer(&leafLen)))
		if code, _, _ := closeHandle.Call(uintptr(row)); code != 0 {
			out.err = msiCode(code)
			return out
		}
		if a != 0 || b != 0 {
			out.err = evidence.Partial
			continue
		}
		component, filename := safeGUID(windows.UTF16ToString(id[:])), windows.UTF16ToString(leaf[:])
		if component == "" || !strings.EqualFold(filepath.Ext(filename), ".exe") {
			continue
		}
		var target [1024]uint16
		length := uint32(len(target))
		state, _, _ := installedPath.Call(uintptr(unsafe.Pointer(product)), uintptr(unsafe.Pointer(&id[0])), uintptr(unsafe.Pointer(sid)),
			uintptr(pkg.Context), uintptr(unsafe.Pointer(&target[0])), uintptr(unsafe.Pointer(&length)))
		const installStateLocal = 3
		if int32(state) != installStateLocal {
			if int32(state) < -1 {
				out.err = evidence.Partial
			}
			continue
		}
		exe := windows.UTF16ToString(target[:])
		if !filepath.IsAbs(exe) || !strings.EqualFold(filepath.Ext(exe), ".exe") {
			continue
		}
		canonical := strings.ToLower(filepath.Clean(exe))
		out.byPath[canonical] = append(out.byPath[canonical], packageDeclaration{exe, intelligence.PackageProvenance{Technology: "MSI",
			Package: pkg.ID, Context: map[uint32]string{4: "machine", 1: "current_user_managed", 2: "current_user_unmanaged"}[pkg.Context], Entry: component,
			Source: "Installed MSI product context and local executable component key path"}})
	}
	out.err = evidence.Budget
	return out
}
