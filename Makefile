# Local entry points for the conformance suite. CI runs `lint`, `test`,
# `coverage` and `package`, one step per target.
#
# Nothing here publishes or writes platform state: the repository is the
# delivery.

SHELL := /bin/sh
GO ?= go
COVER_MIN ?= 80

.PHONY: all build lint test coverage package fmt-check vet clean

all: build lint test

# build produces the run entry operators execute.
build:
	$(GO) build -o bin/kos-conformance ./cmd/kos-conformance

fmt-check:
	@unformatted=$$(gofmt -l $$(git ls-files '*.go')); \
	if [ -n "$$unformatted" ]; then \
		echo "gofmt required for:"; echo "$$unformatted"; exit 1; \
	fi

vet:
	$(GO) vet ./...

lint: fmt-check vet

test:
	$(GO) test ./...

# coverage runs the unit tests with every package instrumented and fails below
# COVER_MIN percent of Go statements, so a change cannot lower the floor
# unnoticed. The ratio comes from the statement counts in coverage.out, not from
# go tool cover's rounded display value; a failing test stops the target before
# any coverage is reported.
coverage:
	$(GO) test ./... -count=1 -coverpkg=./... -covermode=set -coverprofile=coverage.out
	@awk -v min=$(COVER_MIN) 'NR == 1 { next } { key = $$1; statements[key] = $$2; if ($$3 + 0 > hits[key]) hits[key] = $$3 + 0 } END { for (key in statements) { total += statements[key]; if (hits[key] > 0) covered += statements[key] }; printf "coverage: %d/%d statements = %.2f%% (minimum %s%%)\n", covered, total, 100 * covered / total, min; exit !(total > 0 && covered * 100 >= min * total) }' coverage.out

# package writes this product's extension artifact through the SDK packing path;
# it prints the artifact path and the digest a component install names.
package:
	$(GO) run ./cmd/kos-conformance-package -out dist

clean:
	rm -rf bin dist
