// Command kos-conformance is the distribution's run entry: it prints the case
// set and its digest, and runs the case set against one provider under the
// operator's identity. It has no product page and writes no capability state.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/tsic404/kos-conformance/acceptance"
)

// registry holds the provider implementations this binary links. A distribution
// that ships implementations registers them here; this repository ships the
// suite alone, so a run reports every case as not run rather than passing it
// (CONF-C-2).
var registry = acceptance.Registry{}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes one command line and returns the status the entry exits with.
// It keeps the command shape and every stream the process uses, so the entry
// stays testable without forking the binary.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 1 {
		usage(stderr)
		return 2
	}
	var err error
	switch args[0] {
	case "cases":
		err = printCases(stdout)
	case "digest":
		err = printDigest(stdout)
	case "run":
		return runCaseSet(args[1:], stdout, stderr)
	default:
		usage(stderr)
		return 2
	}
	if err != nil {
		return fail(stderr, err)
	}
	return 0
}

// fail writes one entry error and returns the status a failed command exits
// with.
func fail(stderr io.Writer, err error) int {
	fmt.Fprintln(stderr, "kos-conformance:", err)
	return 1
}

// usage states the three commands and the run flags.
func usage(stderr io.Writer) {
	fmt.Fprint(stderr, `usage: kos-conformance <command> [flags]

commands:
  cases    print the distribution case set and its digest
  digest   print the case-set digest a run is compared with
  run      run the case set against one provider

run flags:
  -provider string              provider under test (required)
  -distribution-digest string   the distribution's recorded digest (required)
  -json                         print the report as JSON
`)
}

// printCases prints the shipped case set with its digest.
func printCases(stdout io.Writer) error {
	return acceptance.Cases(stdout, acceptance.Standard())
}

// printDigest prints the case-set digest alone, which a distribution records.
func printDigest(stdout io.Writer) error {
	fmt.Fprintln(stdout, acceptance.Standard().Digest())
	return nil
}

// runCaseSet executes the case set against one provider and writes the report.
// A conclusion other than passed exits non-zero after the report is written, so
// a caller scripting the entry sees the verdict.
func runCaseSet(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("run", flag.ContinueOnError)
	flags.SetOutput(stderr)
	provider := flags.String("provider", "", "provider under test")
	distributionDigest := flags.String("distribution-digest", "", "the distribution's recorded digest")
	asJSON := flags.Bool("json", false, "print the report as JSON")
	if err := flags.Parse(args); err != nil {
		return fail(stderr, err)
	}
	if *provider == "" {
		return fail(stderr, fmt.Errorf("run needs -provider"))
	}
	if *distributionDigest == "" {
		return fail(stderr, fmt.Errorf("run needs -distribution-digest: a run without the record cannot be comparable"))
	}
	report := acceptance.NewRunner(acceptance.Standard(), registry).Run(context.Background(), *provider, *distributionDigest)
	var err error
	if *asJSON {
		err = acceptance.JSON(stdout, report)
	} else {
		err = acceptance.Text(stdout, report)
	}
	if err != nil {
		return fail(stderr, err)
	}
	if report.Verdict != acceptance.VerdictPassed {
		return 1
	}
	return 0
}
