
.PHONY: all build test clean fmt lint security vulncheck licenses secrets mutation

all: fmt lint test

build:
	go build ./...

test:
	go test -race -timeout 120s $$(go list ./... | grep -v /examples/)

clean:
	go clean

fmt:
	go fmt ./...

lint:
	golangci-lint run

# Security gates (ADR-0011). The tools must be on PATH; CI installs pinned
# versions (.github/workflows/security.yml) and runs these same targets.
# ALLOWED_LICENSES is the one licence allow-list: adding a licence is a
# maintainer decision in a reviewed change to this line (ADR-0010).
ALLOWED_LICENSES := Apache-2.0,BSD-2-Clause,BSD-3-Clause,ISC,MIT,MPL-2.0

security: vulncheck licenses secrets

vulncheck:
	govulncheck ./...

licenses:
	go-licenses check ./... --allowed_licenses=$(ALLOWED_LICENSES)

secrets:
	gitleaks git --redact --no-banner --exit-code 1 .

# Mutation lane (ADR-0016). Needs gremlins and jq on PATH.
mutation:
	scripts/mutation-check.sh
