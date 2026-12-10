package kosbackup_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
	"sort"
	"testing"

	kosbackup "github.com/tsic404/kos-backup"
	"github.com/tsic404/kos-sdk/packaging"
	"github.com/tsic404/kosd/pkg/extension"
)

// TestPackage__manifestIsTheDeclaration keeps the packaged manifest and the
// author document one value: an install request must receive the window the
// declaration names, not a second, hand-built copy (KOSD-C-17, KOSD-C-18).
func TestPackage__manifestIsTheDeclaration(t *testing.T) {
	pkg, _, err := kosbackup.Package()
	if err != nil {
		t.Fatalf("pack kos-backup: %v", err)
	}
	if pkg.Manifest.Identifier != kosbackup.ExtensionID {
		t.Fatalf("identifier %q, want %q", pkg.Manifest.Identifier, kosbackup.ExtensionID)
	}
	if pkg.Manifest.Version != kosbackup.Version {
		t.Fatalf("version %q, want %q", pkg.Manifest.Version, kosbackup.Version)
	}
	if len(pkg.Manifest.Contributions.Apps) != 1 {
		t.Fatalf("declared apps %d, want the one window", len(pkg.Manifest.Contributions.Apps))
	}
	got := pkg.Manifest.Contributions.Apps[0]
	want := kosbackup.App()
	if got.ID != want.ID || got.Name != want.Name || got.Version != want.Version ||
		got.Icon != want.Icon || got.Entry != want.Entry ||
		got.Window.Width != want.Window.Width || got.Window.Height != want.Window.Height ||
		got.Window.MinWidth != want.Window.MinWidth || got.Window.MinHeight != want.Window.MinHeight ||
		got.Window.Resizable != want.Window.Resizable || got.Window.Mode != want.Window.Mode ||
		got.Window.DefaultState != want.Window.DefaultState {
		t.Fatalf("packaged app %+v does not equal the declaration %+v", got, want)
	}
	if got.Permissions == nil || len(got.Permissions) != 0 {
		t.Fatalf("packaged permissions %v, want the declared empty set", got.Permissions)
	}
	if got.Backend != nil {
		t.Fatalf("packaged app declares backend %+v, want UI-only", got.Backend)
	}
}

// TestPackage__archiveCarriesTheManifestItsAssetsAndTheDigest holds the archive
// entry set: exactly the declaration, every UI asset and the digest, so no
// asset ships outside the digest and none the manifest names is missing
// (SDK-C-4).
func TestPackage__archiveCarriesTheManifestItsAssetsAndTheDigest(t *testing.T) {
	pkg, archive, err := kosbackup.Package()
	if err != nil {
		t.Fatalf("pack kos-backup: %v", err)
	}
	assets, err := kosbackup.Assets()
	if err != nil {
		t.Fatalf("read the assets: %v", err)
	}
	want := []string{packaging.ManifestEntry}
	for _, asset := range assets {
		want = append(want, asset.Path)
	}
	want = append(want, packaging.DigestEntry)
	sort.Strings(want)

	entries := archiveEntries(t, archive)
	got := make([]string, 0, len(entries))
	for name := range entries {
		got = append(got, name)
	}
	sort.Strings(got)
	if len(got) != len(want) {
		t.Fatalf("archive entries %v, want %v", got, want)
	}
	for index := range got {
		if got[index] != want[index] {
			t.Fatalf("archive entries %v, want %v", got, want)
		}
	}
	if _, carried := entries[pkg.Manifest.Contributions.Apps[0].Icon]; !carried {
		t.Fatalf("manifest icon %q is not a package entry", pkg.Manifest.Contributions.Apps[0].Icon)
	}
}

// TestPackage__verifiesAgainstItsOwnDigest is the install path's check: the
// bytes the build writes pass verification against the digest it prints, so an
// install request naming it has a package that resolves (KOSD-C-17).
func TestPackage__verifiesAgainstItsOwnDigest(t *testing.T) {
	pkg, archive, err := kosbackup.Package()
	if err != nil {
		t.Fatalf("pack kos-backup: %v", err)
	}
	verified, err := packaging.Verify(archive, pkg.Digest)
	if err != nil {
		t.Fatalf("the package does not verify against its digest: %v", err)
	}
	if verified.Manifest.Identifier != kosbackup.ExtensionID {
		t.Fatalf("verified identifier %q, want %q", verified.Manifest.Identifier, kosbackup.ExtensionID)
	}
}

// TestPackage__isDeterministic keeps two builds of the same source equal: a
// digest that moved between builds would make every install request stale
// (SDK-C-4).
func TestPackage__isDeterministic(t *testing.T) {
	first, firstArchive, err := kosbackup.Package()
	if err != nil {
		t.Fatalf("pack kos-backup: %v", err)
	}
	second, secondArchive, err := kosbackup.Package()
	if err != nil {
		t.Fatalf("pack kos-backup again: %v", err)
	}
	if first.Digest != second.Digest {
		t.Fatalf("digest changed between builds: %q then %q", first.Digest, second.Digest)
	}
	if !bytes.Equal(firstArchive, secondArchive) {
		t.Fatal("the archive changed between builds of the same source")
	}
}

// TestPackage__manifestParsesInTheKernel reads the manifest.json the archive
// carries and parses it with the kernel's declaration parser. The packer
// validated the author document against the SDK; this case proves the bytes an
// install request receives are still accepted by the kernel's closed field set
// (KOSD-C-17, KOSD-C-18).
func TestPackage__manifestParsesInTheKernel(t *testing.T) {
	pkg, archive, err := kosbackup.Package()
	if err != nil {
		t.Fatalf("pack kos-backup: %v", err)
	}
	content, carried := archiveEntries(t, archive)[packaging.ManifestEntry]
	if !carried {
		t.Fatalf("the package carries no %s", packaging.ManifestEntry)
	}
	declaration, err := extension.Parse(content)
	if err != nil {
		t.Fatalf("the kernel rejected the packed manifest: %v", err)
	}
	if declaration.Identifier != kosbackup.ExtensionID {
		t.Fatalf("packed identifier %q, want %q", declaration.Identifier, kosbackup.ExtensionID)
	}
	if components := declaration.Dependencies.Components; len(components) != 0 {
		t.Fatalf("packed declaration requires installed components %+v, want none", components)
	}
	if len(declaration.Contributions.Apps) != 1 {
		t.Fatalf("packed declaration contributes %d apps, want 1", len(declaration.Contributions.Apps))
	}
	app := declaration.Contributions.Apps[0]
	if app.Entry != kosbackup.AppEntry {
		t.Fatalf("packed app entry %q, want %q", app.Entry, kosbackup.AppEntry)
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(content, &fields); err != nil {
		t.Fatalf("read the packed manifest fields: %v", err)
	}
	wantFields := []string{
		"identifier", "version", "frameworkVersion", "contributions",
		"dependencies", "permissions", "configuration", "retention",
	}
	sort.Strings(wantFields)
	gotFields := make([]string, 0, len(fields))
	for name := range fields {
		gotFields = append(gotFields, name)
	}
	sort.Strings(gotFields)
	if len(gotFields) != len(wantFields) {
		t.Fatalf("packed manifest fields %v, want %v", gotFields, wantFields)
	}
	for index := range gotFields {
		if gotFields[index] != wantFields[index] {
			t.Fatalf("packed manifest fields %v, want %v", gotFields, wantFields)
		}
	}
	if pkg.Manifest.Identifier != declaration.Identifier {
		t.Fatalf("package manifest %q and packed manifest %q differ", pkg.Manifest.Identifier, declaration.Identifier)
	}
}

func archiveEntries(t *testing.T, archive []byte) map[string][]byte {
	t.Helper()
	decompressed, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		t.Fatalf("read the package archive: %v", err)
	}
	defer decompressed.Close()
	entries := map[string][]byte{}
	reader := tar.NewReader(decompressed)
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("walk the package archive: %v", err)
		}
		content, err := io.ReadAll(reader)
		if err != nil {
			t.Fatalf("read archive entry %q: %v", header.Name, err)
		}
		entries[header.Name] = content
	}
	return entries
}
