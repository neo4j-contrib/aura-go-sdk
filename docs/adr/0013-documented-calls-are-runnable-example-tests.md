---
type: adr
area: sdk
date: 2026-12-23
deciders: aura-go-sdk maintainers
name: 0013-documented-calls-are-runnable-example-tests
status: accepted
tags:
  - docs
  - testing
title: Documented calls are runnable Example tests
REFERENCES:
  - "[[adr/0003-v2beta1-scope-is-one-flat-option-set-where-the-last-option-wins]]"
  - "[[adr/0004-request-bodies-come-first-and-scope-options-trail]]"
---

# ADR-0013: Documented calls are runnable Example tests

## Context

The SDK's usage is documented in `docs/v1.md`, `docs/v2beta1.md` and
the programs under `examples/`. The markdown snippets are never compiled,
and the programs compile but need live Aura credentials to run, so
neither proves that a documented call still works. Relate runs every
public example in CI as a doctest. Go's equivalent is the `Example`
function: it is compiled, run by `go test`, its printed output is
compared with its `// Output:` comment, and pkg.go.dev shows it beside
the identifier it documents.

## Decision

1. The core usage patterns are `Example` functions in `example_test.go`
   in each package, run against an `httptest` server that stands in for
   the Aura API and prints the method and path of each request.
2. Every `Example` has an `// Output:` comment, so it is checked, not only
   compiled.
3. The first set covers: creating a client and listing (both packages);
   the v2beta1 scope rules — defaults, a per-call override, last option
   wins
   ([ADR-0003](./0003-v2beta1-scope-is-one-flat-option-set-where-the-last-option-wins.md));
   a body-first `Create`
   ([ADR-0004](./0004-request-bodies-come-first-and-scope-options-trail.md));
   and a validation error naming the option to use.
4. A change to one of these patterns updates its `Example` in the same
   change. A new pattern worth documenting gets an `Example`.
5. `examples/` stays as end-to-end programs against a real account; the
   markdown docs may quote an `Example` body.
6. An `Example` reads like user code and exits with `log.Fatal`;
   `.golangci.yml` excludes gocritic's `exitAfterDefer` for
   `example_test.go` files, and nothing else.

## Alternatives considered

- **Extract and compile the markdown snippets.** Rejected: snippets are
  fragments, and compiling them proves less than running them.
- **Run `examples/` in CI.** Rejected: they need real credentials and
  create billable resources.
- **Testable examples for every method.** Rejected for now: the patterns
  are shared across services, so one example per pattern documents them
  without dozens of near-copies.

## Consequences

- The scope precedence rules are shown, and checked, on pkg.go.dev.
- An `Example` breaks when the request path or error text it shows
  changes, which is the point: the documentation is updated with the code.
