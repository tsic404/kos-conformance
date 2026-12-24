// Command kos-conformance-package writes this product's extension artifact and
// its digest sidecar through the SDK packing path. It is author tooling:
// distributing the artifact and installing it as a system component use the
// standard channel, not this command.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/tsic404/kos-conformance/release"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes one command line and returns the status the entry exits with.
func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet(os.Args[0], flag.ContinueOnError)
	flags.SetOutput(stderr)
	out := flags.String("out", "dist", "directory the artifact is written to")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0 // -h is a successful request for the help it just printed
		}
		return 2 // the flag package has already written the usage
	}

	pkg, archive, err := release.Package()
	if err != nil {
		return fail(stderr, "pack %s: %v", release.Identifier, err)
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return fail(stderr, "create output directory %s: %v", *out, err)
	}
	name := filepath.Join(*out, release.Identifier+"-"+release.Version+".tgz")
	if err := os.WriteFile(name, archive, 0o644); err != nil {
		return fail(stderr, "write artifact %s: %v", name, err)
	}
	digestPath := name + ".digest"
	if err := os.WriteFile(digestPath, []byte(pkg.Digest.String()+"\n"), 0o644); err != nil {
		return fail(stderr, "write digest %s: %v", digestPath, err)
	}
	fmt.Fprintf(stdout, "artifact: %s\ndigest: %s\n", name, pkg.Digest)
	return 0
}

// fail writes one entry error and returns the status a failed command exits
// with.
func fail(stderr io.Writer, format string, args ...any) int {
	fmt.Fprintf(stderr, format+"\n", args...)
	return 1
}
