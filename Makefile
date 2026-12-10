# Local entry points for the backup window application. CI runs `verify`,
# `unit`, `gate-test`, `integration`, `coverage` and `package`, one step per
# target.
#
# The artifact is built by the pack entry, which goes through the kos-sdk
# packer; the browser-side data surface and its cases run under the Node test
# runner, because the window is UI-only and has no server of its own.
#
# Nothing here pushes or publishes: the repository is the delivery.

SHELL := /bin/sh
GO ?= go
NODE ?= node
JS ?= $(NODE)
DIST ?= dist

.PHONY: all build package verify fmt-check vet js-check lint unit gate-test integration coverage test clean

all: verify test

build: package

# package writes the artifact an install request names and prints its digest.
package:
	$(GO) run ./cmd/kos-backup-pack -out $(DIST)

verify: fmt-check vet js-check

fmt-check:
	@unformatted=$$(gofmt -l $$(git ls-files '*.go')); \
	if [ -n "$$unformatted" ]; then \
		echo "gofmt required for:"; echo "$$unformatted"; exit 1; \
	fi

vet:
	$(GO) vet ./...

# js-check parses every module the window loads and every case, so a syntax
# error is caught here rather than in a browser console.
js-check:
	@for file in $$(git ls-files '*.js'); do $(NODE) --check "$$file" || exit 1; done

lint: verify

# unit is the migrated suite: the Go packages that ship production code and the
# browser modules under tests/unit.
unit:
	$(GO) test . ./cmd/... -count=1
	@files=$$(git ls-files --cached --others --exclude-standard -- ':(glob)tests/unit/**/*.test.js'); $(JS) --test $$files

# gate-test exercises the coverage gate's lcov validation: a complete report
# passes, and malformed or incomplete reports fail with their diagnosis.
gate-test:
	bash hack/coverage_gate_test.sh

# integration keeps the install/uninstall contract evidence that needs the whole
# install path; it is deliberately not part of the coverage denominator.
integration:
	$(GO) test ./tests/integration/... -count=1 -v

# coverage is the one gate: raw Go statement counts and Node line counts, with
# the Node source-completeness guard. GO_RUN and NODE_NAME_PATTERN select a real
# subset of tests without changing the denominator.
coverage:
	@status=0; \
	COVERAGE_MIN=$(COVERAGE_MIN) GO_RUN='$(GO_RUN)' GO=$(GO) bash hack/coverage.sh go || status=1; \
	COVERAGE_MIN=$(COVERAGE_MIN) NODE_NAME_PATTERN='$(NODE_NAME_PATTERN)' JS=$(JS) bash hack/coverage.sh node || status=1; \
	exit $$status

# test is the full local entry: the unit suite and the install contract case.
test: unit integration

COVERAGE_MIN ?= 80
GO_RUN ?= .
NODE_NAME_PATTERN ?=

clean:
	rm -rf $(DIST)
