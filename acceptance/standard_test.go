package acceptance_test

import (
	"strings"
	"testing"

	"github.com/tsic404/kos-conformance"
	"github.com/tsic404/kos-conformance/acceptance"
)

// TestStandard__ShipsEveryGroupWithAttributedCases checks the shipped set a run
// reports: all four groups present, every case carrying its contract entry and
// criterion version, and one digest a distribution can record (CONF-C-1,
// CONF-C-3).
func TestStandard__ShipsEveryGroupWithAttributedCases(t *testing.T) {
	distribution := acceptance.Standard()
	cases := distribution.Cases()
	if len(cases) == 0 {
		t.Fatalf("the shipped distribution carries no case")
	}
	groups := make(map[conformance.Group]int, len(conformance.Groups()))
	for _, c := range cases {
		groups[c.Group]++
		if len(c.Objectives) == 0 {
			t.Fatalf("case %q verifies no contract entry", c.ID)
		}
		if c.CriterionVersion == "" {
			t.Fatalf("case %q names no criterion version", c.ID)
		}
	}
	for _, group := range conformance.Groups() {
		if groups[group] == 0 {
			t.Fatalf("the shipped distribution has no %q case", group)
		}
	}
	digest := distribution.Digest()
	if !strings.HasPrefix(digest, "sha256:") || len(digest) != len("sha256:")+64 {
		t.Fatalf("digest is %q, want sha256:<hex>", digest)
	}
}

// TestStandard__IsStableAcrossCalls keeps the shipped digest reproducible: two
// runs of the same suite compare against the same record (CONF-AC-2).
func TestStandard__IsStableAcrossCalls(t *testing.T) {
	first, second := acceptance.Standard(), acceptance.Standard()
	if first.Digest() != second.Digest() {
		t.Fatalf("digests %q and %q differ between two calls", first.Digest(), second.Digest())
	}
}
