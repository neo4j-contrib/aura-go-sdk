---
type: adr
area: sdk
date: 2026-12-23
deciders: aura-go-sdk maintainers
name: 0017-the-go-directive-names-a-patched-supported-release
status: accepted
tags:
  - dependencies
  - security
  - toolchain
title: The go directive names a patched, supported release
REFERENCES:
  - "[[adr/0011-ci-scans-for-vulnerabilities-licences-and-secrets]]"
  - "[[adr/0012-a-wider-lint-set-and-code-shape-guards-run-in-ci]]"
---

# ADR-0017: The go directive names a patched, supported release

## Context

`go.mod` declared `go 1.24`, a release the Go team no longer supports.
Every CI job reads its Go version from `go.mod` (`go-version-file`), so the
SDK was built, tested and linted on an unsupported toolchain. Go 1.27.4
has standard-library vulnerabilities that the SDK's code reaches;
Go 1.27.5 fixes them. The vulnerability scan in
[ADR-0011](./0011-ci-scans-for-vulnerabilities-licences-and-secrets.md)
runs on the latest stable Go, so it could not see this gap.

## Decision

1. The `go` directive in `go.mod` names a full patch release of a
   supported Go version: `go 1.27.5`.
2. When a Go security release fixes a vulnerability the SDK reaches, the
   directive moves to that patch release in its own pull request.
3. When the oldest supported Go minor version changes, the directive moves
   to a supported minor version.
4. CI keeps reading the version from `go.mod`; no workflow pins its own Go
   version, except the security scan, which uses the latest stable release.
5. The pinned golangci-lint version must be built with a Go release at
   least as new as the directive. It moves in the same pull request as the
   directive when it is not.
6. Raising the directive is recorded as a changie `Changed` fragment,
   because it raises the minimum Go version for every consumer.

## Alternatives considered

- **Keep `go 1.24` and add a `toolchain go1.27.5` line.** Rejected: the SDK
  would still claim support for a release that no longer gets security
  fixes, and consumers would keep building it on unpatched standard
  libraries.
- **Declare only the minor version (`go 1.27`).** Rejected: it lets
  consumers build on Go 1.27.0–1.27.4, which have vulnerabilities the SDK
  reaches.

## Consequences

- Consumers need Go 1.27.5 or later. With the default `GOTOOLCHAIN=auto`,
  the go command downloads it for them; with `GOTOOLCHAIN=local` an older
  toolchain refuses to build the module.
- CI builds, tests and lints on the same patched release that consumers
  are told to use.
- golangci-lint moves from v2.11.4 to v2.15.0, because v2.11.4 predates
  Go 1.27 ([ADR-0012](./0012-a-wider-lint-set-and-code-shape-guards-run-in-ci.md)).
