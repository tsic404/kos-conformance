package acceptance_test

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/tsic404/kos-conformance"
	"github.com/tsic404/kos-conformance/acceptance"
)

// reportedIDs lists the case identifiers of one result list.
func reportedIDs(results []acceptance.Result) []string {
	list := make([]string, 0, len(results))
	for _, result := range results {
		list = append(list, result.Case.ID)
	}
	return list
}

// requiredObjectives is the frozen contract coverage each group must report
// (CONF-C-1): a case that verifies one entry cannot replace another.
var requiredObjectives = map[conformance.Group][]string{
	conformance.GroupCapability: {"KOSD-C-09", "KOSD-C-10", "KOSD-C-11"},
	conformance.GroupProvider:   {"KOSD-C-47", "KOSD-C-48"},
	conformance.GroupExtension:  {"KOSD-C-17", "KOSD-C-18", "KOSD-C-19", "KOSD-C-20"},
	conformance.GroupApp:        {"KOSD-C-73", "KOSD-C-75"},
}

// TestRun__CarriesEveryCaseWithItsGroupAndContractEntry covers CONF-TC-1: one
// failing capability case is listed against its contract entry, every other
// case still reports its result, and the run is not passed (CONF-AC-1).
func TestRun__CarriesEveryCaseWithItsGroupAndContractEntry(t *testing.T) {
	distribution := acceptance.Standard()
	runner := acceptance.NewRunner(distribution, acceptance.Registry{
		"fixture.storage": acceptance.TargetFunc(func(_ context.Context, c conformance.AttributedCase) error {
			if c.ID == "volume.bind" {
				return errors.New("the claim stays pending: the backend volume was not bound")
			}
			return nil
		}),
	})

	report := runner.Run(t.Context(), "fixture.storage", distribution.Digest())

	if len(report.Results) != len(distribution.Cases()) {
		t.Fatalf("report carries %d cases, the distribution ships %d", len(report.Results), len(distribution.Cases()))
	}
	covered := make(map[conformance.Group]map[string]bool, len(conformance.Groups()))
	for _, result := range report.Results {
		if !result.Case.Group.IsKnown() {
			t.Fatalf("case %q carries group %q outside the four groups", result.Case.ID, result.Case.Group)
		}
		if len(result.Case.Objectives) == 0 || result.Case.CriterionVersion == "" {
			t.Fatalf("case %q is reported without contract attribution", result.Case.ID)
		}
		if covered[result.Case.Group] == nil {
			covered[result.Case.Group] = make(map[string]bool, len(requiredObjectives[result.Case.Group]))
		}
		for _, objective := range result.Case.Objectives {
			covered[result.Case.Group][objective] = true
		}
	}
	if len(covered) != len(conformance.Groups()) {
		t.Fatalf("report covers %d groups, want the four groups", len(covered))
	}
	for group, objectives := range requiredObjectives {
		for _, objective := range objectives {
			if !covered[group][objective] {
				t.Fatalf("group %q has no case for its required contract entry %s", group, objective)
			}
		}
	}

	failed := report.Failed()
	if len(failed) != 1 || failed[0].Case.ID != "volume.bind" {
		t.Fatalf("failed list is %v, want the single case volume.bind", reportedIDs(failed))
	}
	if !slices.Contains(failed[0].Case.Objectives, "KOSD-C-09") {
		t.Fatalf("failed case names objectives %v, want KOSD-C-09", failed[0].Case.Objectives)
	}
	if !strings.Contains(failed[0].Detail, "backend volume was not bound") {
		t.Fatalf("failed case records %q, want the observed difference", failed[0].Detail)
	}
	for _, result := range report.Results {
		if result.Case.ID == "volume.bind" {
			continue
		}
		if result.Status != acceptance.StatusPassed {
			t.Fatalf("case %q is %s, want passed: one failure must not change other results", result.Case.ID, result.Status)
		}
	}
	if report.Verdict != acceptance.VerdictFailed {
		t.Fatalf("verdict is %q, want failed: a comparable run with a failing case is not passed", report.Verdict)
	}
	if report.RunDigest != distribution.Digest() {
		t.Fatalf("run digest is %q, want the executed distribution's %q", report.RunDigest, distribution.Digest())
	}
}

// TestUnmetPrerequisite__RecordsTheCaseNotRunAndLeavesTheRestPassed covers
// CONF-TC-2: a case whose prerequisite the provider lacks is not run, kept
// apart from failures and never counted as a pass (CONF-AC-1).
func TestUnmetPrerequisite__RecordsTheCaseNotRunAndLeavesTheRestPassed(t *testing.T) {
	const prerequisite = "no certificate issuer is installed"
	distribution := acceptance.Standard()
	runner := acceptance.NewRunner(distribution, acceptance.Registry{
		"fixture.network": acceptance.TargetFunc(func(_ context.Context, c conformance.AttributedCase) error {
			if c.ID == "endpoint.tls" {
				return fmt.Errorf("%w: %s", acceptance.ErrPrerequisite, prerequisite)
			}
			return nil
		}),
	})

	report := runner.Run(t.Context(), "fixture.network", distribution.Digest())

	notRun := report.NotRun()
	if len(notRun) != 1 || notRun[0].Case.ID != "endpoint.tls" {
		t.Fatalf("not run list is %v, want the single case endpoint.tls", reportedIDs(notRun))
	}
	if !strings.Contains(notRun[0].Detail, prerequisite) {
		t.Fatalf("not run case records %q, want the unmet prerequisite", notRun[0].Detail)
	}
	if failed := report.Failed(); len(failed) != 0 {
		t.Fatalf("failed list is %v, want empty: a missing prerequisite is not a failure", reportedIDs(failed))
	}
	if slices.Contains(reportedIDs(report.Passed()), "endpoint.tls") {
		t.Fatalf("case endpoint.tls is counted as passed although it did not run")
	}
	seen := make(map[string]int, len(report.Results))
	for _, result := range report.Results {
		seen[result.Case.ID]++
	}
	for _, expected := range distribution.Cases() {
		if seen[expected.ID] != 1 {
			t.Fatalf("case %q appears %d times in the report after the unmet prerequisite, want exactly once", expected.ID, seen[expected.ID])
		}
	}
	if len(report.Results) != len(distribution.Cases()) {
		t.Fatalf("report carries %d cases, the distribution ships %d: a not run case must not drop later results", len(report.Results), len(distribution.Cases()))
	}
	if len(report.Passed()) != len(distribution.Cases())-1 {
		t.Fatalf("passed list carries %d of %d cases, want every case but the not run one", len(report.Passed()), len(distribution.Cases()))
	}
	if report.Verdict != acceptance.VerdictFailed {
		t.Fatalf("verdict is %q, want failed: a comparable run that is not fully passing", report.Verdict)
	}
}

// TestUnregisteredProvider__LeavesEveryCaseNotRun keeps the documented promise
// a binary that links no implementation must keep: every case is not run, never
// passed (CONF-C-2).
func TestUnregisteredProvider__LeavesEveryCaseNotRun(t *testing.T) {
	distribution := acceptance.Standard()
	report := acceptance.NewRunner(distribution, acceptance.Registry{}).Run(t.Context(), "fixture.absent", distribution.Digest())

	if len(report.Results) != len(distribution.Cases()) {
		t.Fatalf("report carries %d cases, the distribution ships %d", len(report.Results), len(distribution.Cases()))
	}
	for _, result := range report.Results {
		if result.Status != acceptance.StatusNotRun {
			t.Fatalf("case %q is %s, want not-run for an unregistered provider", result.Case.ID, result.Status)
		}
		if !strings.Contains(result.Detail, "fixture.absent") {
			t.Fatalf("case %q records %q, want the unregistered provider named", result.Case.ID, result.Detail)
		}
	}
	if passed := report.Passed(); len(passed) != 0 {
		t.Fatalf("passed list is %v, want empty: an absent implementation cannot pass a case", reportedIDs(passed))
	}
	if failed := report.Failed(); len(failed) != 0 {
		t.Fatalf("failed list is %v, want empty: an absent implementation leaves cases not run", reportedIDs(failed))
	}
	if report.Verdict != acceptance.VerdictFailed {
		t.Fatalf("verdict is %q, want failed: a not run case is not a pass", report.Verdict)
	}
	if report.RunDigest != distribution.Digest() {
		t.Fatalf("run digest is %q, want the distribution's %q", report.RunDigest, distribution.Digest())
	}
}

// TestForeignRecord__IsIncomparableWhileEveryCasePassed covers CONF-TC-4 and
// its positive counterpart: a fully passing run against a foreign record is
// incomparable with both digests readable, while the same run against the
// recorded digest is passed (CONF-AC-2).
func TestForeignRecord__IsIncomparableWhileEveryCasePassed(t *testing.T) {
	distribution := acceptance.Standard()
	runner := acceptance.NewRunner(distribution, acceptance.Registry{
		"fixture.storage": acceptance.TargetFunc(func(context.Context, conformance.AttributedCase) error { return nil }),
	})
	recorded := "sha256:" + strings.Repeat("0", sha256.Size*2)

	report := runner.Run(t.Context(), "fixture.storage", recorded)

	if report.Verdict != acceptance.VerdictIncomparable {
		t.Fatalf("verdict is %q, want incomparable: the digest differs from the record", report.Verdict)
	}
	if report.DistributionDigest != recorded {
		t.Fatalf("report carries record %q, want %q", report.DistributionDigest, recorded)
	}
	if report.RunDigest != distribution.Digest() {
		t.Fatalf("report carries run digest %q, want %q", report.RunDigest, distribution.Digest())
	}
	if failed, notRun := report.Failed(), report.NotRun(); len(failed) != 0 || len(notRun) != 0 {
		t.Fatalf("run has %d failed and %d not run cases, want every case passed", len(failed), len(notRun))
	}

	matched := runner.Run(t.Context(), "fixture.storage", distribution.Digest())
	if matched.Verdict != acceptance.VerdictPassed {
		t.Fatalf("verdict with a matching record is %q, want passed", matched.Verdict)
	}
}

// TestRun__ReportsTheDigestOfTheCaseSetItExecuted covers the runner half of
// CONF-TC-3: a changed judgement or a removed case changes the digest the run
// reports, so a run can never be compared against a set it did not execute.
func TestRun__ReportsTheDigestOfTheCaseSetItExecuted(t *testing.T) {
	distribution := acceptance.Standard()
	targets := acceptance.Registry{
		"fixture.storage": acceptance.TargetFunc(func(context.Context, conformance.AttributedCase) error { return nil }),
	}
	runner := acceptance.NewRunner(distribution, targets)
	first := runner.Run(t.Context(), "fixture.storage", distribution.Digest())
	repeated := runner.Run(t.Context(), "fixture.storage", distribution.Digest())
	if first.RunDigest != distribution.Digest() {
		t.Fatalf("run digest is %q, want the distribution's %q", first.RunDigest, distribution.Digest())
	}
	if repeated.RunDigest != first.RunDigest {
		t.Fatalf("two consecutive runs of one distribution report %q and %q, want one digest", first.RunDigest, repeated.RunDigest)
	}

	rebuild := func(mutate func(*conformance.CaseSet) bool) *conformance.Distribution {
		sets := distribution.Sets()
		applied := 0
		for i := range sets {
			if mutate(&sets[i]) {
				applied++
			}
		}
		if applied == 0 {
			t.Fatalf("the mutation reached no case set")
		}
		rebuilt, err := conformance.NewDistribution(sets...)
		if err != nil {
			t.Fatalf("rebuild the distribution: %v", err)
		}
		return rebuilt
	}

	bumped := rebuild(func(set *conformance.CaseSet) bool {
		for i := range set.Cases {
			if set.Cases[i].ID == "volume.bind" {
				set.Cases[i].CriterionVersion = "v2"
				return true
			}
		}
		return false
	})
	changed := acceptance.NewRunner(bumped, targets).Run(t.Context(), "fixture.storage", bumped.Digest())
	if changed.RunDigest == first.RunDigest || changed.DistributionDigest == first.DistributionDigest {
		t.Fatalf("run digest %q survives a criterion change, want one different from %q", changed.RunDigest, first.RunDigest)
	}

	reduced := rebuild(func(set *conformance.CaseSet) bool {
		if set.ID != "kos/conformance/storage-volume-v1" {
			return false
		}
		set.Cases = set.Cases[:len(set.Cases)-1]
		return true
	})
	shortened := acceptance.NewRunner(reduced, targets).Run(t.Context(), "fixture.storage", reduced.Digest())
	if shortened.RunDigest == first.RunDigest {
		t.Fatalf("run digest %q survives a case leaving the collection", shortened.RunDigest)
	}
}
