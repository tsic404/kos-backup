package kosbackup_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	kosbackup "github.com/tsic404/kos-backup"
)

// TestAssets__returnsEveryEmbeddedFileSortedWithPackagePaths holds the package
// content the digest covers: every UI file, each once, in path order, under the
// one asset root (SDK-C-4).
func TestAssets__returnsEveryEmbeddedFileSortedWithPackagePaths(t *testing.T) {
	assets, err := kosbackup.Assets()
	if err != nil {
		t.Fatalf("read the assets: %v", err)
	}
	if len(assets) == 0 {
		t.Fatal("the package carries no UI asset")
	}
	seen := make(map[string]bool, len(assets))
	for index, asset := range assets {
		if !strings.HasPrefix(asset.Path, kosbackup.AssetRoot+"/") {
			t.Fatalf("asset %q is outside %q", asset.Path, kosbackup.AssetRoot)
		}
		if seen[asset.Path] {
			t.Fatalf("asset %q appears twice", asset.Path)
		}
		seen[asset.Path] = true
		if index > 0 && assets[index-1].Path >= asset.Path {
			t.Fatalf("assets are not in path order: %q before %q", assets[index-1].Path, asset.Path)
		}
		if len(asset.Content) == 0 {
			t.Fatalf("asset %q is empty", asset.Path)
		}
	}
}

// TestAssets__carriesTheWindowEntryItsModulesAndIcon holds the document the
// manifest names and the modules it loads; a package missing one would render
// an incomplete window (KOSD-C-73).
func TestAssets__carriesTheWindowEntryItsModulesAndIcon(t *testing.T) {
	assets, err := kosbackup.Assets()
	if err != nil {
		t.Fatalf("read the assets: %v", err)
	}
	paths := make(map[string]bool, len(assets))
	for _, asset := range assets {
		paths[asset.Path] = true
	}
	for _, want := range []string{
		"assets/index.html",
		"assets/icon.svg",
		"assets/app/window.css",
		"assets/app/main.js",
		"assets/app/model.js",
		"assets/app/render.js",
		"assets/app/control.js",
		"assets/app/actions.js",
		"assets/app/policy.js",
	} {
		if !paths[want] {
			t.Fatalf("the package does not carry %q", want)
		}
	}
}

// TestAssets__bytesEqualTheFilesOnDisk keeps the embedded copy and the files
// the window is developed against the same bytes; a digest over one while the
// other ships would not describe the installed window (SDK-C-4).
func TestAssets__bytesEqualTheFilesOnDisk(t *testing.T) {
	assets, err := kosbackup.Assets()
	if err != nil {
		t.Fatalf("read the assets: %v", err)
	}
	for _, asset := range assets {
		want, err := os.ReadFile(filepath.FromSlash(asset.Path))
		if err != nil {
			t.Fatalf("read %q from disk: %v", asset.Path, err)
		}
		if string(asset.Content) != string(want) {
			t.Fatalf("embedded %q differs from the file on disk", asset.Path)
		}
	}
}
