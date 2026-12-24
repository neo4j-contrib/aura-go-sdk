---
type: adr
area: sdk
date: 2026-12-23
deciders: aura-go-sdk maintainers
name: 0012-a-wider-lint-set-and-code-shape-guards-run-in-ci
status: accepted
tags:
  - ci
  - lint
  - testing
title: A wider lint set and code-shape guards run in CI
REFERENCES:
  - "[[adr/0003-v2beta1-scope-is-one-flat-option-set-where-the-last-option-wins]]"
  - "[[adr/0010-gates-are-fixed-or-escalated-never-bypassed]]"
---

# ADR-0012: A wider lint set and code-shape guards run in CI

## Context

CI ran four linters (govet, errcheck, staticcheck, unused). Review rounds
kept reporting problems a tool could catch: a request path built by hand
instead of through a path helper, missing doc comments on exported
identifiers, error comparisons that fail on wrapped errors. A probe of
the wider golangci-lint set found three hand-built paths already on
`main`, in breach of
[ADR-0003](./0003-v2beta1-scope-is-one-flat-option-set-where-the-last-option-wins.md).
Relate prevents recurring findings with clippy and custom guards; Go has
golangci-lint and `go/ast`.

## Decision

1. `.golangci.yml` enables, beyond the four: correctness linters
   (bodyclose, contextcheck, noctx, nilerr, errorlint, exhaustive with a
   default case counting as exhaustive, gosec), documentation and naming
   (revive's `exported` rule, errname, misspell), simplicity (gocritic,
   unconvert, usestdlibvars, copyloopvar, intrange) and hygiene
   (forbidigo against printing from library code, nolintlint requiring a
   named linter and a reason, thelper).
2. Exclusions are by path and stated in the config: `examples/` may print
   and exit from `main`; tests may assert concrete error types. Any other
   exclusion or `//nolint` needs a reason and a reviewed change
   ([ADR-0010](./0010-gates-are-fixed-or-escalated-never-bypassed.md)).
3. A rule a linter cannot express becomes a Go test that inspects the
   source with `go/ast`. The first is `TestNoHandBuiltPaths` in `v2beta1`:
   the target passed to every `api.Get`/`Post`/`Patch`/`Put`/`Delete` call
   must be a `utils.*Path` call, or a local variable assigned only from one.
   The check sits where the target is used, so no way of building a path
   by hand (literal, `fmt.Sprintf`, suffix, query) slips past it.
4. The current findings are fixed in the change that enables the
   linters; the gate starts green with no baseline.

## Alternatives considered

- **Every available linter.** Rejected: style-only linters (perfsprint,
  unparam) produced churn without catching defects.
- **A custom `go/analysis` analyzer** run by golangci-lint. Rejected for
  now: a plugin needs its own module and build step; a `go/ast` test runs
  under `go test` with nothing extra.
- **Leave it to review.** Rejected: the same findings recurred across pull
  requests and cost review rounds.

## Consequences

- New exported identifiers need godoc-form comments, which `go doc` and
  pkg.go.dev show to users.
- A new v2beta1 endpoint with a sub-path gets a helper in
  `internal/utils/path_helpers.go`; the guard rejects anything else.
- Upgrading golangci-lint can surface new findings; they are fixed in the
  upgrade change.
