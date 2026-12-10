package release_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/tsic404/kos-sdk/manifest"
	"github.com/tsic404/kos-sdk/packaging"

	"github.com/tsic404/kos-conformance/release"
)

// readManifest returns the package entries and the declaration inside the
// artifact this product packs.
func readManifest(t *testing.T, archive []byte) ([]string, map[string]any) {
	t.Helper()
	compressed, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		t.Fatalf("read the package archive: %v", err)
	}
	defer compressed.Close()
	names := make([]string, 0, 2)
	var declared map[string]any
	reader := tar.NewReader(compressed)
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("read the package archive: %v", err)
		}
		names = append(names, header.Name)
		if header.Name != packaging.ManifestEntry {
			continue
		}
		if err := json.NewDecoder(reader).Decode(&declared); err != nil {
			t.Fatalf("decode %s: %v", packaging.ManifestEntry, err)
		}
	}
	slices.Sort(names)
	if declared == nil {
		t.Fatalf("the package carries no %s", packaging.ManifestEntry)
	}
	return names, declared
}

// TestPackage__CarriesTheSdkFieldSetAndNoContribution pins the artifact this
// product ships: exactly the manifest fields the framework defines, this
// identity and version, and empty blocks rather than defaulted-away ones
// (KOSD-C-17, KOSD-C-18).
func TestPackage__CarriesTheSdkFieldSetAndNoContribution(t *testing.T) {
	pkg, archive, err := release.Package()
	if err != nil {
		t.Fatalf("pack %s: %v", release.Identifier, err)
	}

	names, declared := readManifest(t, archive)
	if want := []string{"digest", packaging.ManifestEntry}; !slices.Equal(names, want) {
		t.Fatalf("package entries = %v, want %v", names, want)
	}

	fields := make([]string, 0, len(declared))
	for field := range declared {
		fields = append(fields, field)
	}
	slices.Sort(fields)
	want := slices.Clone(manifest.ExtensionManifestFields)
	slices.Sort(want)
	if !slices.Equal(fields, want) {
		t.Fatalf("manifest fields = %v, want %v", fields, want)
	}

	if id, _ := declared["id"].(string); id != release.Identifier {
		t.Fatalf("declared id = %q, want %q", id, release.Identifier)
	}
	if version, _ := declared["version"].(string); version != release.Version {
		t.Fatalf("declared version = %q, want %q", version, release.Version)
	}
	if framework, _ := declared["frameworkVersion"].(string); framework != release.FrameworkVersion {
		t.Fatalf("declared framework version = %q, want %q", framework, release.FrameworkVersion)
	}
	for _, block := range []string{"contributions", "permissions", "config", "status", "uninstallRetention"} {
		declaredBlock, ok := declared[block].(map[string]any)
		if !ok || len(declaredBlock) != 0 {
			t.Fatalf("declared %s = %v, want the empty block the framework requires", block, declared[block])
		}
	}
	if pkg.Manifest.ID != release.Identifier || pkg.Manifest.Version != release.Version {
		t.Fatalf("package declares %s@%s, want %s@%s", pkg.Manifest.ID, pkg.Manifest.Version, release.Identifier, release.Version)
	}
	if !strings.HasPrefix(pkg.Digest.String(), "sha256:") {
		t.Fatalf("package digest = %q, want sha256:<hex>", pkg.Digest)
	}
}

// TestPackage__VerifiesWithItsOwnDigestAndRefusesAForeignDigest pins the
// verification an install path runs on this artifact (KOSD-C-17).
func TestPackage__VerifiesWithItsOwnDigestAndRefusesAForeignDigest(t *testing.T) {
	pkg, archive, err := release.Package()
	if err != nil {
		t.Fatalf("pack %s: %v", release.Identifier, err)
	}

	verified, err := packaging.Verify(archive, pkg.Digest)
	if err != nil {
		t.Fatalf("verify the artifact with its own digest: %v", err)
	}
	if verified.Manifest.ID != release.Identifier {
		t.Fatalf("verified artifact declares %q, want %q", verified.Manifest.ID, release.Identifier)
	}

	foreign := packaging.Digest("sha256:" + strings.Repeat("0", 64))
	if _, err := packaging.Verify(archive, foreign); !errors.Is(err, packaging.ErrDigestMismatch) {
		t.Fatalf("verify against a foreign digest = %v, want %v", err, packaging.ErrDigestMismatch)
	}
}

// TestPackage__IsDeterministic keeps two packs of one declaration comparable,
// so the recorded digest identifies the artifact rather than the moment it was
// built.
func TestPackage__IsDeterministic(t *testing.T) {
	first, _, err := release.Package()
	if err != nil {
		t.Fatalf("pack %s: %v", release.Identifier, err)
	}
	second, _, err := release.Package()
	if err != nil {
		t.Fatalf("pack %s twice: %v", release.Identifier, err)
	}
	if first.Digest != second.Digest {
		t.Fatalf("digests %q and %q differ between two packs", first.Digest, second.Digest)
	}
}
