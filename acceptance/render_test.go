package acceptance

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/tsic404/kos-conformance"
)

// reportUnderTest runs the shipped case set with one failed and one not run
// case against a record from another case set, so the two digests differ and
// every report section carries a row.
func reportUnderTest(t *testing.T) Report {
	t.Helper()
	distribution := Standard()
	recorded := "sha256:" + strings.Repeat("0", 64)
	return NewRunner(distribution, Registry{
		"fixture.storage": TargetFunc(func(_ context.Context, c conformance.AttributedCase) error {
			switch c.ID {
			case "volume.bind":
				return errors.New("the backend volume was not bound")
			case "endpoint.tls":
				return ErrPrerequisite
			}
			return nil
		}),
	}).Run(context.Background(), "fixture.storage", recorded)
}

// listSection returns the block under one list heading, so a row is checked
// where it belongs instead of anywhere in the report.
func listSection(t *testing.T, text, title string) string {
	t.Helper()
	for _, chunk := range strings.Split(text, "\n\n") {
		if strings.HasPrefix(chunk, title+" (") {
			return chunk
		}
	}
	t.Fatalf("report has no %q section:\n%s", title, text)
	return ""
}

// TestCases__WritesTheDigestAndEveryCaseUnderItsGroup pins the case-set
// listing an operator reads before a run.
func TestCases__WritesTheDigestAndEveryCaseUnderItsGroup(t *testing.T) {
	distribution := Standard()
	var out bytes.Buffer
	if err := Cases(&out, distribution); err != nil {
		t.Fatalf("write the case set: %v", err)
	}
	text := out.String()
	if !strings.Contains(text, "digest: "+distribution.Digest()+"\n") {
		t.Fatalf("listing does not carry the distribution digest")
	}
	for _, group := range conformance.Groups() {
		if !strings.Contains(text, "\n"+string(group)+"\n") {
			t.Fatalf("listing has no %q group heading", group)
		}
	}
	for _, c := range distribution.Cases() {
		if !strings.Contains(text, c.ID) {
			t.Fatalf("listing has no row for case %q", c.ID)
		}
	}
	if !strings.Contains(text, "KOSD-C-09@v1") {
		t.Fatalf("listing does not carry the contract attribution")
	}
}

// TestText__WritesBothDigestsTheVerdictAndSeparateLists pins the text report:
// the conclusion, both digests under their own labels, one row per case, and
// the failed and not run rows under their own headings (CONF-AC-1, CONF-AC-2).
func TestText__WritesBothDigestsTheVerdictAndSeparateLists(t *testing.T) {
	report := reportUnderTest(t)
	if report.RunDigest == report.DistributionDigest {
		t.Fatalf("report carries one digest for both fields, so the label check cannot tell them apart")
	}
	var out bytes.Buffer
	if err := Text(&out, report); err != nil {
		t.Fatalf("write the report: %v", err)
	}
	text := out.String()

	if !strings.Contains(text, "provider:            fixture.storage\n") {
		t.Fatalf("report does not name the provider")
	}
	if !strings.Contains(text, "run digest:          "+report.RunDigest+"\n") {
		t.Fatalf("report does not carry the run digest under its own label")
	}
	if !strings.Contains(text, "distribution digest: "+report.DistributionDigest+"\n") {
		t.Fatalf("report does not carry the distribution digest under its own label")
	}
	if !strings.Contains(text, "verdict:             incomparable\n") {
		t.Fatalf("report does not carry the incomparable verdict for a foreign record")
	}

	failed := listSection(t, text, "failed")
	if want := "  [capability] kos/conformance/storage-volume-v1 volume.bind (KOSD-C-09@v1): the backend volume was not bound"; !strings.Contains(failed, want) {
		t.Fatalf("failed section is %q, want the failing capability row %q", failed, want)
	}
	if strings.Contains(failed, "endpoint.tls") {
		t.Fatalf("failed section carries the not run case: %q", failed)
	}
	notRun := listSection(t, text, "not run")
	if want := "  [capability] kos/conformance/network-http-endpoint-v1 endpoint.tls (KOSD-C-09@v1): prerequisite unmet"; !strings.Contains(notRun, want) {
		t.Fatalf("not run section is %q, want the unrun capability row %q", notRun, want)
	}
	if strings.Contains(notRun, "volume.bind") {
		t.Fatalf("not run section carries the failed case: %q", notRun)
	}

	for _, result := range report.Results {
		want := fmt.Sprintf("  %-7s  %s %s  %s@%s", result.Status, result.Case.SetID, result.Case.ID, strings.Join(result.Case.Objectives, ","), result.Case.CriterionVersion)
		if !strings.Contains(text, want) {
			t.Fatalf("report body has no row %q for case %q", want, result.Case.ID)
		}
	}
}

// TestJSON__CarriesRowsAndSeparateFailedAndNotRunLists pins the machine-readable
// report against the same rows a text report carries (CONF-AC-1, CONF-AC-2).
func TestJSON__CarriesRowsAndSeparateFailedAndNotRunLists(t *testing.T) {
	report := reportUnderTest(t)
	if report.RunDigest == report.DistributionDigest {
		t.Fatalf("report carries one digest for both fields, so the JSON check cannot tell them apart")
	}
	var out bytes.Buffer
	if err := JSON(&out, report); err != nil {
		t.Fatalf("write the JSON report: %v", err)
	}

	var view struct {
		Provider           string `json:"provider"`
		DistributionDigest string `json:"distributionDigest"`
		RunDigest          string `json:"runDigest"`
		Verdict            string `json:"verdict"`
		Results            []struct {
			Group            string   `json:"group"`
			Set              string   `json:"set"`
			Capability       string   `json:"capability"`
			Version          string   `json:"version"`
			Case             string   `json:"case"`
			Description      string   `json:"description"`
			Objectives       []string `json:"objectives"`
			CriterionVersion string   `json:"criterionVersion"`
			Status           string   `json:"status"`
			Detail           string   `json:"detail"`
		} `json:"results"`
		Failed []struct {
			Case   string `json:"case"`
			Status string `json:"status"`
		} `json:"failed"`
		NotRun []struct {
			Case   string `json:"case"`
			Status string `json:"status"`
		} `json:"notRun"`
	}
	if err := json.Unmarshal(out.Bytes(), &view); err != nil {
		t.Fatalf("decode the JSON report: %v", err)
	}
	if view.Provider != "fixture.storage" || view.Verdict != "incomparable" {
		t.Fatalf("report is %s/%s, want fixture.storage/incomparable", view.Provider, view.Verdict)
	}
	if view.RunDigest != report.RunDigest || view.DistributionDigest != report.DistributionDigest {
		t.Fatalf("report digests are %q/%q, want the run's %q and the record's %q", view.RunDigest, view.DistributionDigest, report.RunDigest, report.DistributionDigest)
	}
	if view.RunDigest == view.DistributionDigest {
		t.Fatalf("report writes one digest for both fields")
	}
	if len(view.Results) != len(report.Results) {
		t.Fatalf("report carries %d rows, want %d", len(view.Results), len(report.Results))
	}
	statuses := make(map[string]int, 3)
	for i, row := range view.Results {
		want := report.Results[i]
		statuses[row.Status]++
		if row.Case != want.Case.ID || row.Status != string(want.Status) {
			t.Fatalf("row %d is %s/%s, want %s/%s", i, row.Case, row.Status, want.Case.ID, want.Status)
		}
		if row.Group != string(want.Case.Group) || row.Set != want.Case.SetID || row.Capability != want.Case.Capability || row.Version != want.Case.Version {
			t.Fatalf("row %q carries %s/%s/%s/%s, want %s/%s/%s/%s", row.Case, row.Group, row.Set, row.Capability, row.Version, want.Case.Group, want.Case.SetID, want.Case.Capability, want.Case.Version)
		}
		if row.Description != want.Case.Description || !slices.Equal(row.Objectives, want.Case.Objectives) || row.CriterionVersion != want.Case.CriterionVersion {
			t.Fatalf("row %q carries %q %v@%s, want %q %v@%s", row.Case, row.Description, row.Objectives, row.CriterionVersion, want.Case.Description, want.Case.Objectives, want.Case.CriterionVersion)
		}
	}
	for _, status := range []string{"passed", "failed", "not-run"} {
		if statuses[status] == 0 {
			t.Fatalf("results statuses are %v, want %q represented", statuses, status)
		}
	}
	if len(view.Failed) != 1 || view.Failed[0].Case != "volume.bind" || view.Failed[0].Status != "failed" {
		t.Fatalf("failed list is %v, want volume.bind as failed", view.Failed)
	}
	if len(view.NotRun) != 1 || view.NotRun[0].Case != "endpoint.tls" || view.NotRun[0].Status != "not-run" {
		t.Fatalf("not run list is %v, want endpoint.tls as not-run", view.NotRun)
	}
}

// errWriter refuses every write, so a renderer that silently drops the error
// would report success for a report nobody received.
type errWriter struct{}

func (errWriter) Write([]byte) (int, error) { return 0, errors.New("the stream is closed") }

// TestRenderers__ReturnTheWriterError keeps a failed write visible instead of
// letting the run entry exit zero on a report it never delivered.
func TestRenderers__ReturnTheWriterError(t *testing.T) {
	distribution := Standard()
	report := reportUnderTest(t)

	tests := []struct {
		name string
		call func() error
	}{
		{name: "case set", call: func() error { return Cases(errWriter{}, distribution) }},
		{name: "text report", call: func() error { return Text(errWriter{}, report) }},
		{name: "JSON report", call: func() error { return JSON(errWriter{}, report) }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.call()
			if err == nil || !strings.Contains(err.Error(), "the stream is closed") {
				t.Fatalf("write error is %v, want the writer's error", err)
			}
		})
	}
}
