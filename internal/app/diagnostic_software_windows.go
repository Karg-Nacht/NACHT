// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"runtime"
	"slices"
	"strings"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
	"nacht/internal/evidence"
	"nacht/internal/scan"
)

var diagnosticMSI = windows.NewLazySystemDLL("msi.dll")

func collectMSI(ctx context.Context, _ *App) ([]evidence.DiagnosticRow, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	enumerate := diagnosticMSI.NewProc("MsiEnumProductsExW")
	property := diagnosticMSI.NewProc("MsiGetProductInfoExW")
	if err := enumerate.Find(); err != nil {
		return nil, evidence.SourceAbsent
	}
	rows := []evidence.DiagnosticRow{}
	failure := error(nil)
	for _, scope := range []uint32{4, 1, 2} {
		since := len(rows)
		for index := 0; index < 384; index++ {
			if ctx.Err() != nil {
				return rows, ctx.Err()
			}
			var product [39]uint16
			var sid [256]uint16
			var actual uint32
			length := uint32(len(sid))
			var sidOut *uint16
			var sidLength *uint32
			if scope != 4 {
				sidOut, sidLength = &sid[0], &length
			}
			code, _, _ := enumerate.Call(0, 0, uintptr(scope), uintptr(index), uintptr(unsafe.Pointer(&product[0])),
				uintptr(unsafe.Pointer(&actual)), uintptr(unsafe.Pointer(sidOut)), uintptr(unsafe.Pointer(sidLength)))
			if code == uintptr(windows.ERROR_NO_MORE_ITEMS) {
				break
			}
			if code != 0 {
				reason := msiCode(code)
				scopeRow := factRow(fmt.Sprintf("msi-context-%d", scope))
				scopeRow.Reason, scopeRow.Native = diagnosticMissing(reason), windowsErrorCode(reason)
				rows = append(rows, scopeRow)
				failure = errors.Join(failure, reason)
				break
			}
			id := safeGUID(windows.UTF16ToString(product[:]))
			if id == "" || actual != scope {
				return rows, evidence.Malformed
			}
			row := factRow(fmt.Sprintf("%s/%d", id, actual))
			fact(row, "technology", "MSI")
			fact(row, "product_code", id)
			fact(row, "context", map[uint32]string{4: "machine", 1: "current_user_managed", 2: "current_user_unmanaged"}[actual])
			var user *uint16
			if actual != 4 && sid[0] != 0 {
				user = &sid[0]
			}
			pkg := &evidence.InstalledPackage{Kind: "MSI", ID: id, Context: actual, SID: windows.UTF16ToString(sid[:])}
			for field, prop := range map[string]string{"name": "InstalledProductName", "version": "VersionString", "publisher": "Publisher", "install_date": "InstallDate", "product_state": "State",
				"_root": "InstallLocation", "_cache": "LocalPackage"} {
				var value [1024]uint16
				n := uint32(len(value))
				p := windows.StringToUTF16Ptr(prop)
				code, _, _ := property.Call(uintptr(unsafe.Pointer(&product[0])), uintptr(unsafe.Pointer(user)), uintptr(actual), uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&value[0])), uintptr(unsafe.Pointer(&n)))
				if field == "_root" || field == "_cache" {
					if code == 0 && field == "_root" {
						pkg.Root = windows.UTF16ToString(value[:])
					} else if code == 0 {
						pkg.Cache = windows.UTF16ToString(value[:])
					}
				} else if code != 0 {
					row.Missing[field] = diagnosticMissing(msiCode(code))
				} else {
					textFact(row, field, windows.UTF16ToString(value[:]), evidence.ObjectAbsent)
				}
			}
			row.Package = pkg
			rows = append(rows, row)
			if index%32 == 31 {
				publishDiagnostic(ctx, rows)
			}
			if len(rows) >= 768 {
				return rows, evidence.Budget
			}
		}
		if len(rows)-since >= 384 {
			failure = errors.Join(failure, evidence.Budget)
		}
	}
	return rows, failure
}

func msiCode(code uintptr) error {
	switch code {
	case uintptr(windows.ERROR_ACCESS_DENIED):
		return errorsWithCode(evidence.Restricted, "msi", code)
	case 1605, 1608:
		return errorsWithCode(evidence.ObjectAbsent, "msi", code)
	case uintptr(windows.ERROR_MORE_DATA):
		return errorsWithCode(evidence.Budget, "msi", code)
	}
	return errorsWithCode(evidence.Transient, "msi", code)
}

// Use the inbox Windows Runtime projection for the current identity only.
const readAppxPackages = `
$ErrorActionPreference = 'Stop'
try {
    [Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)
    $manager = [Windows.Management.Deployment.PackageManager,Windows.Management.Deployment,ContentType=WindowsRuntime]::new()
    $rows = [System.Collections.Generic.List[object]]::new()
    foreach ($package in $manager.FindPackagesForUser('')) {
        $id = $package.Id
        $version = $id.Version
        $root = ''
        try { $root = $package.InstalledLocation.Path } catch {}
        $rows.Add([pscustomobject]@{
            Name = $id.Name
            Family = $id.FamilyName
            FullName = $id.FullName
            Version = ('{0}.{1}.{2}.{3}' -f $version.Major,$version.Minor,$version.Build,$version.Revision)
            Architecture = [string]$id.Architecture
            Framework = $package.IsFramework
            Root = $root
            Publisher = $id.Publisher
        })
        if ($rows.Count -ge 385) { break }
    }
    Microsoft.PowerShell.Utility\ConvertTo-Json -InputObject @($rows.ToArray()) -Compress -Depth 3
} catch [System.UnauthorizedAccessException] {
    exit 5
} catch {
    exit 1
}
`

func collectMSIX(ctx context.Context, _ *App) ([]evidence.DiagnosticRow, error) {
	out, err := systemUtility(ctx, `WindowsPowerShell\v1.0\powershell.exe`,
		[]string{"-NoProfile", "-NoLogo", "-NonInteractive", "-EncodedCommand", powershellEncoded(readAppxPackages)}, 1<<20)
	if errors.Is(err, os.ErrNotExist) {
		return nil, evidence.SourceAbsent
	}
	if err != nil {
		return nil, err
	}
	var packages []struct {
		Name, Family, FullName, Version, Architecture, Root, Publisher string
		Framework                                                      *bool
	}
	if json.Unmarshal(out, &packages) != nil {
		return nil, evidence.Malformed
	}
	rows := []evidence.DiagnosticRow{}
	seen := map[string]bool{}
	for _, pkg := range packages[:min(len(packages), 384)] {
		key := strings.ToLower(pkg.FullName)
		if key == "" {
			return rows, evidence.Malformed
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		row := factRow(pkg.FullName)
		fact(row, "technology", "MSIX")
		fact(row, "context", "current_user")
		textFact(row, "name", pkg.Name, evidence.Unknown)
		textFact(row, "package_family", pkg.Family, evidence.Unknown)
		textFact(row, "package_full_name", pkg.FullName, evidence.Unknown)
		textFact(row, "version", pkg.Version, evidence.Unknown)
		textFact(row, "architecture", pkg.Architecture, evidence.Unknown)
		optionalMetric(row, "framework", pkg.Framework)
		row.Package = &evidence.InstalledPackage{Kind: "MSIX", ID: pkg.FullName, Family: pkg.Family,
			Root: pkg.Root, Name: pkg.Name, Publisher: pkg.Publisher, Version: pkg.Version}
		rows = append(rows, row)
	}
	if len(packages) > 384 {
		return rows, evidence.Budget
	}
	return rows, nil
}

func powershellEncoded(source string) string {
	words := utf16.Encode([]rune(source))
	data := make([]byte, 2*len(words))
	for index, word := range words {
		binary.LittleEndian.PutUint16(data[2*index:], word)
	}
	return base64.StdEncoding.EncodeToString(data)
}

func attachMSIRegistry(result *scan.Result) {
	apps, ok := result.Data.([]applicationInfo)
	if !ok || result.Intelligence == nil {
		return
	}
	byCode := map[string][]applicationInfo{}
	for _, app := range apps {
		if app.productCode != "" {
			byCode[app.productCode] = append(byCode[app.productCode], app)
		}
	}
	for i, dataset := range result.Intelligence.Diagnostics {
		if dataset.Provider != "PV21-msi" {
			continue
		}
		dataset.Rows = slices.Clone(dataset.Rows)
		for j, row := range dataset.Rows {
			for _, app := range byCode[row.Values["product_code"]] {
				if app.productCode == "" || !strings.EqualFold(app.productCode, row.Values["product_code"]) {
					continue
				}
				machine := row.Values["context"] == "machine"
				if machine != strings.HasPrefix(app.Scope, "machine") {
					continue
				}
				row.Values = maps.Clone(row.Values)
				dataset.Rows[j] = row
				if !machine {
					// The uninstall key identifies the user, but does not encode managed status.
					fact(row, "uninstall_registration_same_user", true)
					continue
				}
				fact(row, "uninstall_registry_view", app.Scope)
				break
			}
		}
		result.Intelligence.Diagnostics[i] = dataset
	}
}
