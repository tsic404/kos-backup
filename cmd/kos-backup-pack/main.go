// Command kos-backup-pack writes the kos-backup artifact and its digest sidecar
// and prints the digest an install request names (KOSD-C-17). It is the build
// entry the Makefile and the release use; it reads no product identity and no
// install source, so the bytes it writes are the same bytes any author would
// get from the same declaration and assets (SDK-C-4).
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/tsic404/kos-backup"
)

func main() {
	os.Exit(execute(os.Args[1:], os.Stdout, os.Stderr))
}

// execute runs one invocation and returns the process exit code the flag
// package's ExitOnError mode gave this command before it was split for tests:
// 0 for -h/--help after usage, 2 for an unknown or invalid argument, 1 when the
// artifact cannot be written, 0 on success. Parse diagnostics go to stderr once
// and nothing is written for either parse outcome.
func execute(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("kos-backup-pack", flag.ContinueOnError)
	flags.SetOutput(stderr)
	out := flags.String("out", "dist", "directory the artifact is written to")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if err := pack(*out, stdout); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

// pack writes the artifact one invocation asks for, writes its digest sidecar
// and prints the archive path and digest. The output directory is created when
// absent, so a first build needs no preparation; the file name and digest come
// from the package the product built, never from the arguments.
func pack(out string, stdout io.Writer) error {
	pkg, archive, err := kosbackup.Package()
	if err != nil {
		return fmt.Errorf("pack %s: %w", kosbackup.ExtensionID, err)
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return fmt.Errorf("create %s: %w", out, err)
	}
	name := fmt.Sprintf("%s-%s.tar.gz", pkg.Manifest.Identifier, pkg.Manifest.Version)
	target := filepath.Join(out, name)
	if err := os.WriteFile(target, archive, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", target, err)
	}
	digestPath := target + ".digest"
	if err := os.WriteFile(digestPath, []byte(pkg.Digest.String()+"\n"), 0o644); err != nil {
		return fmt.Errorf("write digest %s: %w", digestPath, err)
	}
	fmt.Fprintf(stdout, "%s %s\n", target, pkg.Digest)
	return nil
}
