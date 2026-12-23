---
type: adr
area: sdk
date: 2026-10-01
deciders: aura-go-sdk maintainers
name: 0005-a-golden-file-test-locks-the-exported-api-surface
status: accepted
tags:
  - api-stability
  - testing
title: A golden-file test locks the exported API surface
REFERENCES:
  - "[[adr/0008-v2beta1-surface-changes-are-expected-and-recorded-as-changed]]"
---

# ADR-0005: A golden-file test locks the exported API surface

## Context

Adding a method to an exported interface, or renaming an exported field,
breaks callers but still compiles inside this repository. Nothing failed
when that happened, so a surface change could ship without a changelog
entry or a deliberate review. Recorded after the fact.

## Decision

1. `TestAPISurface` runs in the `aura` root and in `v2beta1`. It renders
   every exported const, var, func, type, method and interface method of
   the package to deterministic text, with bodies, doc comments and
   receiver names stripped, and compares it to `testdata/api_surface.golden`.
2. Any difference fails the test, whether or not it breaks the build.
3. A deliberate change regenerates the golden file with
   `UPDATE_GOLDEN=1 go test . ./v2beta1 -run TestAPISurface` and commits
   the diff in the same pull request. The golden diff is the contract
   change under review.
4. A red test with no golden update in the diff is treated as an
   accidental surface change and investigated, not regenerated.

## Alternatives considered

- **`apidiff` or `gorelease` only.** Not rejected but deferred: they report
  compatibility against a released version, while the golden file makes
  every change visible in the pull request itself. They may be added as a
  further gate.
- **Review by eye.** Rejected: interface additions were missed.

## Consequences

- Every surface change is visible in review as a small text diff.
- A golden change in the v1 root is a compatibility question; in
  `v2beta1` it is expected and recorded as `Changed`
  ([ADR-0008](./0008-v2beta1-surface-changes-are-expected-and-recorded-as-changed.md)).
- Doc-comment-only edits do not touch the golden file.
