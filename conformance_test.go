package conformance_test

import (
	"strings"
	"testing"

	"github.com/tsic404/kos-conformance"
)

// fixtureCase is the valid case every fixture starts from.
func fixtureCase(id string) conformance.Case {
	return conformance.Case{
		ID:               id,
		Description:      "the fixture holds",
		Objectives:       []string{"KOSD-C-09"},
		CriterionVersion: "v1",
	}
}

// fixtureSet is a valid set every case of the table starts from.
func fixtureSet() conformance.CaseSet {
	return conformance.CaseSet{
		ID:      "kos/conformance/fixture-v1",
		Group:   conformance.GroupCapability,
		Version: "v1",
		Cases:   []conformance.Case{fixtureCase("fixture.check")},
	}
}

// namedSet returns a valid set of one group carrying one case.
func namedSet(id string, group conformance.Group, caseID string) conformance.CaseSet {
	return conformance.CaseSet{
		ID:      id,
		Group:   group,
		Version: "v1",
		Cases:   []conformance.Case{fixtureCase(caseID)},
	}
}

// mustDistribution builds the distribution or fails the test.
func mustDistribution(t *testing.T, sets ...conformance.CaseSet) *conformance.Distribution {
	t.Helper()
	distribution, err := conformance.NewDistribution(sets...)
	if err != nil {
		t.Fatalf("build the distribution: %v", err)
	}
	return distribution
}

// TestNewDistribution__RefusesSetsAReportCouldNotCarry covers every promise a
// broken set would violate: a case needs a group and a contract entry, a set
// needs an identity, a version and a case, and no identifier is ambiguous
// (CONF-C-1).
func TestNewDistribution__RefusesSetsAReportCouldNotCarry(t *testing.T) {
	mutated := func(mutate func(*conformance.CaseSet)) []conformance.CaseSet {
		set := fixtureSet()
		mutate(&set)
		return []conformance.CaseSet{set}
	}

	tests := []struct {
		name string
		sets []conformance.CaseSet
		want string
	}{
		{
			name: "no case set",
			sets: nil,
			want: "ships no conformance case set",
		},
		{
			name: "case set without an identifier",
			sets: mutated(func(set *conformance.CaseSet) { set.ID = " " }),
			want: "names no identifier",
		},
		{
			name: "case set without a version",
			sets: mutated(func(set *conformance.CaseSet) { set.Version = " " }),
			want: "names no version",
		},
		{
			name: "case set without a case",
			sets: mutated(func(set *conformance.CaseSet) { set.Cases = nil }),
			want: "has no case",
		},
		{
			name: "group outside the four",
			sets: mutated(func(set *conformance.CaseSet) { set.Group = conformance.Group("kernel") }),
			want: "outside the four groups",
		},
		{
			name: "case without an identifier",
			sets: mutated(func(set *conformance.CaseSet) { set.Cases[0].ID = " " }),
			want: "case without an identifier",
		},
		{
			name: "case without a promise",
			sets: mutated(func(set *conformance.CaseSet) { set.Cases[0].Description = " " }),
			want: "states no promise",
		},
		{
			name: "case without a contract entry",
			sets: mutated(func(set *conformance.CaseSet) { set.Cases[0].Objectives = nil }),
			want: "verifies no contract entry",
		},
		{
			name: "case with an empty contract entry",
			sets: mutated(func(set *conformance.CaseSet) { set.Cases[0].Objectives = []string{" "} }),
			want: "names an empty contract entry",
		},
		{
			name: "case without a criterion version",
			sets: mutated(func(set *conformance.CaseSet) { set.Cases[0].CriterionVersion = "" }),
			want: "names no criterion version",
		},
		{
			name: "case declared twice",
			sets: mutated(func(set *conformance.CaseSet) { set.Cases = append(set.Cases, set.Cases[0]) }),
			want: "declares case",
		},
		{
			name: "case set declared twice",
			sets: []conformance.CaseSet{fixtureSet(), fixtureSet()},
			want: "declared twice",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := conformance.NewDistribution(test.sets...); err == nil {
				t.Fatalf("NewDistribution accepted a set a report could not carry")
			} else if !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error is %q, want it to mention %q", err, test.want)
			}
		})
	}
}

// TestCases__OrdersGroupsThenSetsThenCases pins the report order: groups in the
// order the report writes them, sets in declaration order, cases in execution
// order (CONF-C-1).
func TestCases__OrdersGroupsThenSetsThenCases(t *testing.T) {
	distribution := mustDistribution(t,
		namedSet("kos/conformance/app-v1", conformance.GroupApp, "app.first"),
		namedSet("kos/conformance/capability-second-v1", conformance.GroupCapability, "capability.second"),
		namedSet("kos/conformance/capability-first-v1", conformance.GroupCapability, "capability.first"),
		namedSet("kos/conformance/provider-v1", conformance.GroupProvider, "provider.first"),
		namedSet("kos/conformance/extension-v1", conformance.GroupExtension, "extension.first"),
	)

	got := make([]string, 0, len(distribution.Cases()))
	for _, c := range distribution.Cases() {
		got = append(got, string(c.Group)+"/"+c.ID)
	}
	want := []string{
		"capability/capability.second",
		"capability/capability.first",
		"provider/provider.first",
		"extension/extension.first",
		"app/app.first",
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("case order is %v, want %v", got, want)
	}

	sets := distribution.Sets()
	gotSets := make([]string, 0, len(sets))
	for _, set := range sets {
		gotSets = append(gotSets, set.ID)
	}
	wantSets := []string{
		"kos/conformance/app-v1",
		"kos/conformance/capability-second-v1",
		"kos/conformance/capability-first-v1",
		"kos/conformance/provider-v1",
		"kos/conformance/extension-v1",
	}
	if strings.Join(gotSets, ",") != strings.Join(wantSets, ",") {
		t.Fatalf("declared set order is %v, want %v", gotSets, wantSets)
	}
}

// TestSets__ReturnCopiesThatLeaveTheReportedCasesAndDigestUnchanged keeps a
// shipped distribution stable against a caller editing the Sets copy: the
// reported cases and the digest keep the declared values (CONF-C-3).
func TestSets__ReturnCopiesThatLeaveTheReportedCasesAndDigestUnchanged(t *testing.T) {
	distribution := mustDistribution(t, namedSet("kos/conformance/fixture-v1", conformance.GroupCapability, "fixture.check"))
	digest := distribution.Digest()

	sets := distribution.Sets()
	sets[0].Cases[0].ID = "mutated"
	sets[0].Cases[0].Objectives[0] = "KOSD-C-00"

	reported := distribution.Cases()
	if reported[0].ID != "fixture.check" || reported[0].Objectives[0] != "KOSD-C-09" || reported[0].SetID != "kos/conformance/fixture-v1" {
		t.Fatalf("reported case is %+v, want the declared fixture", reported[0])
	}
	if distribution.Digest() != digest {
		t.Fatalf("digest changed from %q to %q after a caller edited a copy", digest, distribution.Digest())
	}
}

// TestDigest__IsStableAcrossDeclarationOrderAndTracksTheJudgedSet covers
// CONF-TC-3: the same case set keeps one digest, a changed judgement or a
// changed collection changes it, and wording alone does not.
func TestDigest__IsStableAcrossDeclarationOrderAndTracksTheJudgedSet(t *testing.T) {
	capability := namedSet("kos/conformance/capability-v1", conformance.GroupCapability, "capability.check")
	app := namedSet("kos/conformance/app-v1", conformance.GroupApp, "app.check")
	first := mustDistribution(t, capability, app)
	second := mustDistribution(t, app, capability)
	if first.Digest() != second.Digest() {
		t.Fatalf("digests %q and %q differ although the same sets were shipped", first.Digest(), second.Digest())
	}
	if !strings.HasPrefix(first.Digest(), "sha256:") {
		t.Fatalf("digest is %q, want sha256:<hex>", first.Digest())
	}

	mutated := func(mutate func(*conformance.CaseSet)) *conformance.Distribution {
		sets := first.Sets()
		applied := false
		for i := range sets {
			if sets[i].ID == capability.ID {
				mutate(&sets[i])
				applied = true
			}
		}
		if !applied {
			t.Fatalf("the mutation reached no case set")
		}
		return mustDistribution(t, sets...)
	}

	if got := mutated(func(set *conformance.CaseSet) { set.Cases[0].CriterionVersion = "v2" }); got.Digest() == first.Digest() {
		t.Fatalf("digest %q survives a criterion version change", got.Digest())
	}
	if got := mutated(func(set *conformance.CaseSet) { set.Cases[0].Objectives = []string{"KOSD-C-10"} }); got.Digest() == first.Digest() {
		t.Fatalf("digest %q survives a contract entry change", got.Digest())
	}
	if got := mutated(func(set *conformance.CaseSet) { set.Cases = append(set.Cases, fixtureCase("capability.extra")) }); got.Digest() == first.Digest() {
		t.Fatalf("digest %q survives the case collection changing", got.Digest())
	}
	if got := mutated(func(set *conformance.CaseSet) { set.Version = "v2" }); got.Digest() == first.Digest() {
		t.Fatalf("digest %q survives a set version change", got.Digest())
	}
	if got := mutated(func(set *conformance.CaseSet) { set.Cases[0].Description = "reworded without changing the judgement" }); got.Digest() != first.Digest() {
		t.Fatalf("digest %q changed on a description rewording although wording is not a criterion", got.Digest())
	}
}

// TestNilDistribution__ReportsNothing keeps the zero value answerable: a nil
// distribution ships no case and no digest.
func TestNilDistribution__ReportsNothing(t *testing.T) {
	var distribution *conformance.Distribution
	if digest := distribution.Digest(); digest != "" {
		t.Fatalf("nil distribution digest is %q, want empty", digest)
	}
	if sets := distribution.Sets(); sets != nil {
		t.Fatalf("nil distribution sets is %v, want nil", sets)
	}
	if cases := distribution.Cases(); cases != nil {
		t.Fatalf("nil distribution cases is %v, want nil", cases)
	}
}

// TestGroups__NameTheFourGroupsInReportOrder pins the closed group set.
func TestGroups__NameTheFourGroupsInReportOrder(t *testing.T) {
	want := []conformance.Group{
		conformance.GroupCapability,
		conformance.GroupProvider,
		conformance.GroupExtension,
		conformance.GroupApp,
	}
	got := conformance.Groups()
	for i, group := range want {
		if got[i] != group || !group.IsKnown() {
			t.Fatalf("group %d is %q (known %t), want %q", i, got[i], got[i].IsKnown(), group)
		}
	}
	if conformance.Group("kernel").IsKnown() {
		t.Fatalf("a group outside the four is reported known")
	}
}
