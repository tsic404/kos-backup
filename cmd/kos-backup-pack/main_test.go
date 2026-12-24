package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	kosbackup "github.com/tsic404/kos-backup"
)

// TestExecute__writesTheNamedArtifactAndDigestIntoANewDirectory is the build
// entry's contract: the file an install request names lands where the arguments
// say, its bytes are the package's, the digest sidecar and the printed digest
// carry the value the request must use, and a successful run writes nothing to
// stderr (KOSD-C-17, SDK-C-4).
func TestExecute__writesTheNamedArtifactAndDigestIntoANewDirectory(t *testing.T) {
	out := filepath.Join(t.TempDir(), "dist")
	var stdout, stderr bytes.Buffer
	if code := execute([]string{"-out", out}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code %d, want 0 (stderr %q)", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr %q, want nothing on success", stderr.String())
	}

	pkg, archive, err := kosbackup.Package()
	if err != nil {
		t.Fatalf("pack the product: %v", err)
	}
	target := filepath.Join(out, pkg.Manifest.Identifier+"-"+pkg.Manifest.Version+".tar.gz")
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read the written artifact: %v", err)
	}
	if !bytes.Equal(got, archive) {
		t.Fatal("the written artifact is not the package's bytes")
	}
	digestFile := target + ".digest"
	sidecar, err := os.ReadFile(digestFile)
	if err != nil {
		t.Fatalf("read the written digest sidecar: %v", err)
	}
	if string(sidecar) != pkg.Digest.String()+"\n" {
		t.Fatalf("digest sidecar = %q, want %q", sidecar, pkg.Digest.String()+"\n")
	}
	want := target + " " + pkg.Digest.String() + "\n"
	if stdout.String() != want {
		t.Fatalf("printed %q, want %q", stdout.String(), want)
	}
}

// TestExecute__helpPrintsUsageOnceAndExitsZero keeps the baseline help
// behaviour: usage on stderr, exit 0, no artifact, and one usage block rather
// than a parse diagnostic stacked on the flag package's own (KOSD-C-17).
func TestExecute__helpPrintsUsageOnceAndExitsZero(t *testing.T) {
	out := t.TempDir()
	var stdout, stderr bytes.Buffer
	if code := execute([]string{"-out", out, "-h"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code %d, want 0 (stderr %q)", code, stderr.String())
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout %q, want nothing for help", stdout.String())
	}
	if printed := strings.Count(stderr.String(), "Usage of kos-backup-pack:"); printed != 1 {
		t.Fatalf("usage printed %d times, want once (stderr %q)", printed, stderr.String())
	}
	entries, err := os.ReadDir(out)
	if err != nil {
		t.Fatalf("read the output directory: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("help wrote %v, want no artifact", entries)
	}
}

// TestExecute__unknownFlagPrintsOneDiagnosticAndExitsTwo keeps the baseline bad
// argument behaviour: the flag diagnostic and one usage block on stderr, exit 2,
// no artifact (KOSD-C-17).
func TestExecute__unknownFlagPrintsOneDiagnosticAndExitsTwo(t *testing.T) {
	out := t.TempDir()
	var stdout, stderr bytes.Buffer
	if code := execute([]string{"-out", out, "-unknown"}, &stdout, &stderr); code != 2 {
		t.Fatalf("exit code %d, want 2 (stderr %q)", code, stderr.String())
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout %q, want nothing for a bad argument", stdout.String())
	}
	text := stderr.String()
	if !strings.Contains(text, "flag provided but not defined: -unknown") {
		t.Fatalf("stderr %q does not name the bad flag", text)
	}
	if printed := strings.Count(text, "Usage of kos-backup-pack:"); printed != 1 {
		t.Fatalf("usage printed %d times, want once (stderr %q)", printed, text)
	}
	entries, err := os.ReadDir(out)
	if err != nil {
		t.Fatalf("read the output directory: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("a bad argument wrote %v, want no artifact", entries)
	}
}

// TestExecute__returnsFailureAndPrintsTheReasonWhenTheArtifactCannotBeWritten
// keeps a build from reporting success over a failed write (KOSD-C-17).
func TestExecute__returnsFailureAndPrintsTheReasonWhenTheArtifactCannotBeWritten(t *testing.T) {
	out := t.TempDir()
	if err := os.Mkdir(filepath.Join(out, kosbackup.ExtensionID+"-"+kosbackup.Version+".tar.gz"), 0o755); err != nil {
		t.Fatalf("occupy the artifact path: %v", err)
	}
	var stdout, stderr bytes.Buffer
	if code := execute([]string{"-out", out}, &stdout, &stderr); code != 1 {
		t.Fatalf("exit code %d, want 1", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout %q, want nothing on failure", stdout.String())
	}
	if !strings.Contains(stderr.String(), "write ") {
		t.Fatalf("stderr %q does not name the failed write", stderr.String())
	}
}

// TestExecute__returnsFailureAndPrintsTheReasonWhenTheDigestCannotBeWritten
// keeps a build from reporting success when only the archive landed and the
// install request would have no digest to verify against (KOSD-C-17).
func TestExecute__returnsFailureAndPrintsTheReasonWhenTheDigestCannotBeWritten(t *testing.T) {
	out := t.TempDir()
	digestPath := filepath.Join(out, kosbackup.ExtensionID+"-"+kosbackup.Version+".tar.gz.digest")
	if err := os.Mkdir(digestPath, 0o755); err != nil {
		t.Fatalf("occupy the digest path: %v", err)
	}
	var stdout, stderr bytes.Buffer
	if code := execute([]string{"-out", out}, &stdout, &stderr); code != 1 {
		t.Fatalf("exit code %d, want 1", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout %q, want nothing on failure", stdout.String())
	}
	if !strings.Contains(stderr.String(), "write digest") {
		t.Fatalf("stderr %q does not name the failed digest write", stderr.String())
	}
}
