---
type: adr
area: process
date: 2026-12-23
deciders: aura-go-sdk maintainers
name: 0011-ci-scans-for-vulnerabilities-licences-and-secrets
status: accepted
tags:
  - ci
  - dependencies
  - security
title: CI scans for vulnerabilities, licences and secrets
REFERENCES:
  - "[[adr/0010-gates-are-fixed-or-escalated-never-bypassed]]"
---

# ADR-0011: CI scans for vulnerabilities, licences and secrets

## Context

The SDK is a public library that handles Aura API credentials. Nothing
checked that its dependencies were free of known vulnerabilities, that
their licences were compatible with the SDK's MIT licence, or that no
credential had been committed. Relate covers these with `cargo-deny` and
gitleaks; Go has direct equivalents.

## Decision

1. A `Security` workflow runs on every pull request, on every push to
   `main`, weekly, and on demand. It has three jobs, each with a pinned
   tool version, and each runs the Makefile target a contributor runs
   locally (`make security`).
2. **Vulnerabilities:** `govulncheck ./...` with the latest stable Go. It
   fails when a known vulnerability is reachable from this module's code.
   The latest Go is used because a caller links the standard library of
   their own toolchain; the gate asks whether the SDK is clean on a
   current, patched Go.
3. **Licences:** `go-licenses check` against one allow-list kept in the
   Makefile: Apache-2.0, BSD-2-Clause, BSD-3-Clause, ISC, MIT and MPL-2.0.
   Adding a licence is a maintainer decision in a reviewed change.
4. **Secrets:** gitleaks scans the full git history. The binary is
   downloaded at a pinned version and checked against its published
   SHA-256.
5. Dependabot opens one grouped upgrade pull request a week each for Go
   modules and GitHub Actions, so fixes arrive before a scan goes red.
6. Each job prints the rule, the fix and the escalation when it fails,
   and none is bypassed
   ([ADR-0010](./0010-gates-are-fixed-or-escalated-never-bypassed.md)).

## Alternatives considered

- **Scheduled scans only, as relate does for advisories.** Rejected: the
  tree is small and the scans take seconds, so running them on every pull
  request costs little and catches a new dependency at the point it is
  added.
- **The gitleaks GitHub Action.** Rejected: it needs a paid licence key
  for organisation repositories; the pinned binary does the same scan.
- **Dependabot alerts alone.** Rejected: they report vulnerable versions,
  not whether the vulnerable code is reachable, and they do not fail a
  pull request.

## Consequences

- A newly published advisory can turn an unrelated pull request red. The
  fix is the dependency upgrade the advisory calls for, which is work that
  needed doing anyway.
- A standard-library advisory turns the gate red until the Go patch
  release is out and picked up by `setup-go`.
- The tool versions and the gitleaks checksum are bumped deliberately, in
  their own change.
