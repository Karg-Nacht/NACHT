// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"nacht/internal/evidence"
	"nacht/internal/intelligence"
	"nacht/internal/security"
)

func TestWave041PackageMatching(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "first.exe")
	if err := os.WriteFile(path, []byte("benign fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	var cache security.FileCache
	file, _ := cache.InspectIdentified(ctx, path, 0, false)
	if file.LocalIdentity == "" {
		t.Fatalf("fixture file identity unavailable: %+v", file)
	}
	item := security.Object{Path: path, File: &file}
	key := intelligence.PackageFileKey(path, &file)
	pkg := &evidence.InstalledPackage{Kind: "MSIX", ID: "PackageFullNameFixture", Family: "FixtureFamily", Root: root,
		Name: "Fixture", Version: "1.0.0.0", Publisher: "CN=Fixture"}
	const manifest = `<Package xmlns="http://schemas.microsoft.com/appx/manifest/foundation/windows10">
		<Identity Name="Fixture" Version="1.0.0.0" Publisher="CN=Fixture"/><Applications>
		<Application Id="Main" Executable="first.exe"/><Application Id="Second" Executable="sub\second.exe"/>
		</Applications></Package>`
	data := parseMSIXDeclarations(strings.NewReader(manifest), pkg)
	if data.err != nil || len(data.byPath) != 2 || data.byPath[key.Path][0].provenance.Entry != "Main" {
		t.Fatalf("package manifest was not projected: %+v", data)
	}
	bad := parseMSIXDeclarations(strings.NewReader(strings.Replace(manifest, "first.exe", "../outside.exe", 1)), pkg)
	if bad.err == nil || len(bad.byPath[key.Path]) != 0 {
		t.Fatal("package path outside its root was accepted")
	}
	if mismatch := parseMSIXDeclarations(strings.NewReader(strings.Replace(manifest, "CN=Fixture", "CN=Different", 1)), pkg); mismatch.err != evidence.Malformed {
		t.Fatalf("mismatched signed identity accepted: %+v", mismatch)
	}
	msi := &evidence.InstalledPackage{Kind: "MSI", ID: "{6B657EBF-FDD3-4733-ADF8-B039664E54B9}", Context: 4, Root: root}
	msiData := packageDeclarations{byPath: map[string][]packageDeclaration{key.Path: {{path,
		intelligence.PackageProvenance{Technology: "MSI", Package: msi.ID, Entry: "component-fixture", Context: "machine", Source: "component key path"}}}}}
	rootKey := strings.ToLower(root)
	for _, tt := range []struct {
		name, want string
		packages   []*evidence.InstalledPackage
		manifest   packageDeclarations
		complete   bool
	}{
		{"packaged", "MATCHED", []*evidence.InstalledPackage{pkg}, data, true},
		{"native MSI component", "MATCHED", []*evidence.InstalledPackage{msi}, data, true},
		{"unpackaged", "UNMATCHED", nil, data, true},
		{"duplicate basename in an unrelated directory", "UNMATCHED", []*evidence.InstalledPackage{pkg},
			packageDeclarations{byPath: map[string][]packageDeclaration{
				strings.ToLower(filepath.Join(root, "another", "first.exe")): data.byPath[key.Path],
			}}, true},
		{"ambiguous registration", "AMBIGUOUS", []*evidence.InstalledPackage{pkg, msi}, data, true},
		{"missing inventory", "UNAVAILABLE", nil, data, false},
		{"inaccessible metadata", "UNAVAILABLE", []*evidence.InstalledPackage{pkg}, packageDeclarations{err: os.ErrPermission}, true},
		{"missing metadata", "UNAVAILABLE", []*evidence.InstalledPackage{pkg}, packageDeclarations{err: evidence.SourceAbsent}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := resolveInstalledExecutable(ctx, item, key.Path, map[string][]*evidence.InstalledPackage{rootKey: tt.packages},
				func(p *evidence.InstalledPackage) packageDeclarations {
					if p.Kind == "MSI" {
						return msiData
					}
					return tt.manifest
				}, tt.complete)
			if got.State != tt.want || (got.State == "MATCHED" || got.State == "AMBIGUOUS") && len(got.Candidates) == 0 {
				t.Fatalf("package result = %+v, want %s", got, tt.want)
			}
		})
	}
	if err := os.WriteFile(path, []byte("fixture content changed"), 0600); err != nil {
		t.Fatal(err)
	}
	got := resolveInstalledExecutable(ctx, item, key.Path, map[string][]*evidence.InstalledPackage{rootKey: {pkg}},
		func(*evidence.InstalledPackage) packageDeclarations { return data }, true)
	if got.State != "UNAVAILABLE" || len(got.Candidates) != 0 {
		t.Fatalf("stale executable identity matched a package: %+v", got)
	}
}
