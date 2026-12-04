package kosbackup_test

import (
	"testing"

	kosbackup "github.com/tsic404/kos-backup"
	"github.com/tsic404/kos-sdk/manifest"
)

// TestDeclarationHasNoComponentDependencies holds the declaration loadable on
// its own: the desktop hosts the window, but the product must not require
// another installed component before it can become Ready (KOSD-AC-72).
func TestDeclarationHasNoComponentDependencies(t *testing.T) {
	declaration, err := kosbackup.Declaration()
	if err != nil {
		t.Fatalf("build the declaration: %v", err)
	}
	result := manifest.ValidateExtensionManifest(declaration)
	if !result.OK() {
		t.Fatalf("the declaration is invalid: %v", result.Issues)
	}
	if components := result.Manifest.Dependencies.Components; len(components) != 0 {
		t.Fatalf("declaration requires installed components %+v, want none", components)
	}
}
