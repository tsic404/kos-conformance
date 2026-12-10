package main

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"github.com/tsic404/kos-conformance/acceptance"
)

// TestRun__PrintsUsageAndExitsTwoWithoutACommand pins the entry's usage path.
func TestRun__PrintsUsageAndExitsTwoWithoutACommand(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if status := run(nil, &stdout, &stderr); status != 2 {
		t.Fatalf("status is %d, want 2 for a missing command", status)
	}
	if stdout.Len() != 0 {
		t.Fatalf("usage wrote to stdout: %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "usage: kos-conformance <command>") {
		t.Fatalf("usage is %q, want the command list", stderr.String())
	}
}

// TestRun__RejectsAnUnknownCommand pins the status a typo exits with.
func TestRun__RejectsAnUnknownCommand(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if status := run([]string{"unknown"}, &stdout, &stderr); status != 2 {
		t.Fatalf("status is %d, want 2 for an unknown command", status)
	}
	if !strings.Contains(stderr.String(), "usage: kos-conformance <command>") {
		t.Fatalf("stderr is %q, want the command list", stderr.String())
	}
}

// TestCasesCommand__PrintsTheDigestAndEveryShippedCase pins what an operator
// reads before choosing a provider.
func TestCasesCommand__PrintsTheDigestAndEveryShippedCase(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if status := run([]string{"cases"}, &stdout, &stderr); status != 0 {
		t.Fatalf("status is %d, want 0: %s", status, stderr.String())
	}
	text := stdout.String()
	if !strings.Contains(text, "digest: "+acceptance.Standard().Digest()) {
		t.Fatalf("listing does not carry the distribution digest")
	}
	for _, c := range acceptance.Standard().Cases() {
		if !strings.Contains(text, c.ID) {
			t.Fatalf("listing has no row for case %q", c.ID)
		}
	}
}

// TestDigestCommand__PrintsTheShippedDistributionDigest pins the value a
// distribution records.
func TestDigestCommand__PrintsTheShippedDistributionDigest(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if status := run([]string{"digest"}, &stdout, &stderr); status != 0 {
		t.Fatalf("status is %d, want 0: %s", status, stderr.String())
	}
	if got, want := strings.TrimSpace(stdout.String()), acceptance.Standard().Digest(); got != want {
		t.Fatalf("digest is %q, want %q", got, want)
	}
}

// TestRunCommand__RequiresProviderAndRecord keeps a run from starting without
// the two flags a comparable result needs (CONF-AC-2).
func TestRunCommand__RequiresProviderAndRecord(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "no flags",
			args: []string{"run"},
			want: "run needs -provider",
		},
		{
			name: "provider only",
			args: []string{"run", "-provider", "fixture.storage"},
			want: "run needs -distribution-digest",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if status := run(test.args, &stdout, &stderr); status != 1 {
				t.Fatalf("status is %d, want 1", status)
			}
			if !strings.Contains(stderr.String(), "kos-conformance: "+test.want) {
				t.Fatalf("stderr is %q, want %q", stderr.String(), test.want)
			}
			if stdout.Len() != 0 {
				t.Fatalf("a refused run wrote a report: %q", stdout.String())
			}
		})
	}
}

// TestRunCommand__ReportsEveryCaseNotRunWithoutALinkedProvider keeps the
// documented behaviour of this binary: no implementation is linked, so every
// case is not run and the conclusion is not passed (CONF-C-2).
func TestRunCommand__ReportsEveryCaseNotRunWithoutALinkedProvider(t *testing.T) {
	distribution := acceptance.Standard()
	var stdout, stderr bytes.Buffer
	status := run([]string{"run", "-provider", "fixture.storage", "-distribution-digest", distribution.Digest()}, &stdout, &stderr)
	if status != 1 {
		t.Fatalf("status is %d, want 1 for a run that is not passed", status)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr is %q, want the report alone", stderr.String())
	}
	text := stdout.String()
	if !strings.Contains(text, "verdict:             failed") {
		t.Fatalf("report does not carry the failed verdict")
	}
	if want := "not run (" + strconv.Itoa(len(distribution.Cases())) + ")"; !strings.Contains(text, want) {
		t.Fatalf("report does not list every case as %q", want)
	}
	if strings.Contains(text, "\nfailed (1)") {
		t.Fatalf("report counts an unrun case as failed")
	}
}

// TestRunCommand__PrintsTheJSONReport pins the -json shape a caller scripts
// against, including the separate not run list.
func TestRunCommand__PrintsTheJSONReport(t *testing.T) {
	distribution := acceptance.Standard()
	var stdout, stderr bytes.Buffer
	status := run([]string{"run", "-provider", "fixture.storage", "-distribution-digest", distribution.Digest(), "-json"}, &stdout, &stderr)
	if status != 1 {
		t.Fatalf("status is %d, want 1 for a run that is not passed", status)
	}

	var view struct {
		Provider string `json:"provider"`
		Verdict  string `json:"verdict"`
		Results  []struct {
			Case   string `json:"case"`
			Status string `json:"status"`
		} `json:"results"`
		Failed []struct {
			Case string `json:"case"`
		} `json:"failed"`
		NotRun []struct {
			Case string `json:"case"`
		} `json:"notRun"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &view); err != nil {
		t.Fatalf("decode the JSON report: %v\n%s", err, stdout.String())
	}
	if view.Provider != "fixture.storage" || view.Verdict != "failed" {
		t.Fatalf("report is %s/%s, want fixture.storage/failed", view.Provider, view.Verdict)
	}
	if len(view.Results) != len(distribution.Cases()) {
		t.Fatalf("report carries %d rows, want %d", len(view.Results), len(distribution.Cases()))
	}
	for _, row := range view.Results {
		if row.Status != "not-run" {
			t.Fatalf("case %q is %s, want not-run without a linked provider", row.Case, row.Status)
		}
	}
	if len(view.Failed) != 0 {
		t.Fatalf("failed list is %v, want empty", view.Failed)
	}
	if len(view.NotRun) != len(distribution.Cases()) {
		t.Fatalf("not run list carries %d cases, want %d", len(view.NotRun), len(distribution.Cases()))
	}
}

// TestRunCommand__RejectsAnUnparsableFlag pins the flag error path: the report
// never starts and the entry exits non-zero.
func TestRunCommand__RejectsAnUnparsableFlag(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if status := run([]string{"run", "-nope"}, &stdout, &stderr); status != 1 {
		t.Fatalf("status is %d, want 1", status)
	}
	if !strings.Contains(stderr.String(), "flag provided but not defined") {
		t.Fatalf("stderr is %q, want the flag error", stderr.String())
	}
}
