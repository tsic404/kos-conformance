package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tsic404/kos-sdk/packaging"

	"github.com/tsic404/kos-conformance/release"
)

// TestPackageCommand__WritesTheArtifactNamedByIdentityAndVersion pins the
// author path: the artifact lands under the identity and version the
// declaration names, and the printed digest verifies it (KOSD-C-17).
func TestPackageCommand__WritesTheArtifactNamedByIdentityAndVersion(t *testing.T) {
	out := filepath.Join(t.TempDir(), "nested", "dist")
	var stdout, stderr bytes.Buffer
	if status := run([]string{"-out", out}, &stdout, &stderr); status != 0 {
		t.Fatalf("status is %d, want 0: %s", status, stderr.String())
	}

	name := filepath.Join(out, release.Identifier+"-"+release.Version+".tgz")
	if _, err := os.Stat(name); err != nil {
		t.Fatalf("artifact %s is missing: %v", name, err)
	}
	text := stdout.String()
	if !strings.Contains(text, "artifact: "+name+"\n") {
		t.Fatalf("output is %q, want the artifact path", text)
	}
	digest := digestFrom(t, text)
	archive, err := os.ReadFile(name)
	if err != nil {
		t.Fatalf("read the artifact: %v", err)
	}
	sidecar, err := os.ReadFile(name + ".digest")
	if err != nil {
		t.Fatalf("read the digest sidecar: %v", err)
	}
	if string(sidecar) != digest.String()+"\n" {
		t.Fatalf("digest sidecar = %q, want %q", sidecar, digest.String()+"\n")
	}
	verified, err := packaging.Verify(archive, digest)
	if err != nil {
		t.Fatalf("verify the written artifact: %v", err)
	}
	if verified.Manifest.ID != release.Identifier {
		t.Fatalf("artifact declares %q, want %q", verified.Manifest.ID, release.Identifier)
	}
}

// TestPackageCommand__FailsOnAnUnusableOutputDirectory keeps the author path
// from claiming success when nothing was written.
func TestPackageCommand__FailsOnAnUnusableOutputDirectory(t *testing.T) {
	file := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatalf("prepare the blocking file: %v", err)
	}
	var stdout, stderr bytes.Buffer
	if status := run([]string{"-out", file}, &stdout, &stderr); status != 1 {
		t.Fatalf("status is %d, want 1", status)
	}
	if !strings.Contains(stderr.String(), "create output directory") {
		t.Fatalf("stderr is %q, want the output directory error", stderr.String())
	}
	if stdout.Len() != 0 {
		t.Fatalf("a failed pack printed %q", stdout.String())
	}
}

// TestPackageCommand__FailsWhenTheDigestSidecarCannotBeWritten keeps a build
// from reporting success when the archive landed but its digest did not, since
// an install request would then have nothing to verify against (KOSD-C-17).
func TestPackageCommand__FailsWhenTheDigestSidecarCannotBeWritten(t *testing.T) {
	out := t.TempDir()
	if err := os.Mkdir(filepath.Join(out, release.Identifier+"-"+release.Version+".tgz.digest"), 0o755); err != nil {
		t.Fatalf("occupy the digest path: %v", err)
	}
	var stdout, stderr bytes.Buffer
	if status := run([]string{"-out", out}, &stdout, &stderr); status != 1 {
		t.Fatalf("status is %d, want 1", status)
	}
	if !strings.Contains(stderr.String(), "write digest") {
		t.Fatalf("stderr is %q, want the digest write error", stderr.String())
	}
	if stdout.Len() != 0 {
		t.Fatalf("a failed pack printed %q", stdout.String())
	}
}

// TestPackageCommand__PrintsHelpAndExitsZero keeps the help request a success:
// the flag package prints the usage under the invoked program name and no
// artifact is written (CLI compatibility).
func TestPackageCommand__PrintsHelpAndExitsZero(t *testing.T) {
	out := t.TempDir()
	var stdout, stderr bytes.Buffer
	if status := run([]string{"-out", out, "-h"}, &stdout, &stderr); status != 0 {
		t.Fatalf("status is %d, want 0 for a help request", status)
	}
	if stdout.Len() != 0 {
		t.Fatalf("help wrote to stdout: %q", stdout.String())
	}
	if want := "Usage of " + os.Args[0] + ":"; !strings.Contains(stderr.String(), want) {
		t.Fatalf("help is %q, want it to start with %q", stderr.String(), want)
	}
	if entries, err := os.ReadDir(out); err != nil {
		t.Fatalf("read the output directory: %v", err)
	} else if len(entries) != 0 {
		t.Fatalf("a help request wrote %d artifact(s)", len(entries))
	}
}

// TestPackageCommand__RejectsAnUnparsableFlag pins the flag error status and
// keeps a bad argument from producing an artifact.
func TestPackageCommand__RejectsAnUnparsableFlag(t *testing.T) {
	out := t.TempDir()
	var stdout, stderr bytes.Buffer
	if status := run([]string{"-out", out, "-nope"}, &stdout, &stderr); status != 2 {
		t.Fatalf("status is %d, want 2", status)
	}
	if !strings.Contains(stderr.String(), "flag provided but not defined") {
		t.Fatalf("stderr is %q, want the flag error", stderr.String())
	}
	if entries, err := os.ReadDir(out); err != nil {
		t.Fatalf("read the output directory: %v", err)
	} else if len(entries) != 0 {
		t.Fatalf("a refused flag wrote %d artifact(s)", len(entries))
	}
}

// digestFrom reads the digest line the command printed.
func digestFrom(t *testing.T, output string) packaging.Digest {
	t.Helper()
	for _, line := range strings.Split(output, "\n") {
		if digest, ok := strings.CutPrefix(line, "digest: "); ok {
			return packaging.Digest(digest)
		}
	}
	t.Fatalf("output is %q, want a digest line", output)
	return ""
}
