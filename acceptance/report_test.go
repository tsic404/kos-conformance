package acceptance

import (
	"testing"

	"github.com/tsic404/kos-conformance"
)

// resultOf builds one row of a report under test.
func resultOf(group conformance.Group, id string, status Status) Result {
	return Result{
		Case: conformance.AttributedCase{
			Group: group,
			SetID: "kos/conformance/fixture-v1",
			Case: conformance.Case{
				ID:               id,
				Objectives:       []string{"KOSD-C-09"},
				CriterionVersion: "v1",
			},
		},
		Status: status,
	}
}

// TestVerdict__IsPassedOnlyWhenTheRecordMatchesAndEveryCasePassed covers the
// three conclusions: a differing digest is incomparable even when every case
// passed, and any case that is not a pass fails a comparable run (CONF-AC-2).
func TestVerdict__IsPassedOnlyWhenTheRecordMatchesAndEveryCasePassed(t *testing.T) {
	const record = "sha256:record"

	tests := []struct {
		name        string
		runDigest   string
		statuses    []Status
		wantVerdict Verdict
	}{
		{
			name:        "matching record and every case passed",
			runDigest:   record,
			statuses:    []Status{StatusPassed, StatusPassed},
			wantVerdict: VerdictPassed,
		},
		{
			name:        "differing record although every case passed",
			runDigest:   "sha256:other",
			statuses:    []Status{StatusPassed, StatusPassed},
			wantVerdict: VerdictIncomparable,
		},
		{
			name:        "matching record with a failed case",
			runDigest:   record,
			statuses:    []Status{StatusPassed, StatusFailed},
			wantVerdict: VerdictFailed,
		},
		{
			name:        "matching record with a not run case",
			runDigest:   record,
			statuses:    []Status{StatusNotRun, StatusPassed},
			wantVerdict: VerdictFailed,
		},
		{
			name:        "differing record with a failed case",
			runDigest:   "sha256:other",
			statuses:    []Status{StatusFailed},
			wantVerdict: VerdictIncomparable,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			report := Report{RunDigest: test.runDigest, DistributionDigest: record}
			for _, status := range test.statuses {
				report.Results = append(report.Results, resultOf(conformance.GroupCapability, "case", status))
			}
			if got := report.verdict(); got != test.wantVerdict {
				t.Fatalf("verdict is %q, want %q", got, test.wantVerdict)
			}
		})
	}
}

// TestReport__ListsEachOutcomeSeparately keeps the passing, failed and not run
// rows in their own lists, a not run case never among the passes (CONF-C-2).
func TestReport__ListsEachOutcomeSeparately(t *testing.T) {
	report := Report{Results: []Result{
		resultOf(conformance.GroupCapability, "passed.one", StatusPassed),
		resultOf(conformance.GroupProvider, "failed.one", StatusFailed),
		resultOf(conformance.GroupApp, "not-run.one", StatusNotRun),
		resultOf(conformance.GroupCapability, "passed.two", StatusPassed),
	}}

	passed := report.Passed()
	if len(passed) != 2 || passed[0].Case.ID != "passed.one" || passed[1].Case.ID != "passed.two" {
		t.Fatalf("passed list is %v, want passed.one and passed.two in report order", ids(passed))
	}
	failed := report.Failed()
	if len(failed) != 1 || failed[0].Case.ID != "failed.one" {
		t.Fatalf("failed list is %v, want failed.one", ids(failed))
	}
	notRun := report.NotRun()
	if len(notRun) != 1 || notRun[0].Case.ID != "not-run.one" {
		t.Fatalf("not run list is %v, want not-run.one", ids(notRun))
	}
}

// ids lists the case identifiers of one result list for failure messages.
func ids(results []Result) []string {
	list := make([]string, 0, len(results))
	for _, result := range results {
		list = append(list, result.Case.ID)
	}
	return list
}
