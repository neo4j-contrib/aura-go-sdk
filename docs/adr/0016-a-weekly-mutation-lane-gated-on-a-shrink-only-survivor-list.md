---
type: adr
area: sdk
date: 2026-12-23
deciders: aura-go-sdk maintainers
name: 0016-a-weekly-mutation-lane-gated-on-a-shrink-only-survivor-list
status: accepted
tags:
  - ci
  - testing
title: A weekly mutation lane gated on a shrink-only survivor list
REFERENCES:
  - "[[adr/0010-gates-are-fixed-or-escalated-never-bypassed]]"
---

# ADR-0016: A weekly mutation lane gated on a shrink-only survivor list

## Context

Line coverage says which code the tests execute, not whether they would
notice it changing. A mutation tester changes the code in small ways
(flips a comparison, negates a condition) and reruns the tests; a mutant
the tests do not notice "survives" and marks a gap. Relate runs
`cargo-mutants` weekly against a shrink-only list of known misses. For Go,
gremlins does the same. A first run over the shipped code took under a
minute: 500 mutants, 338 killed, 57 survived, mostly in token expiry,
retry policy and Prometheus health thresholds.

## Decision

1. A `Mutation` workflow runs `scripts/mutation-check.sh` weekly and on
   demand. It runs gremlins over the module, excluding `examples/` and the
   repository's own tooling, and confirms each kill with one rerun so a
   flaky test is not counted as a kill.
2. The committed `testdata/mutation/known-survivors.txt` lists the
   mutants known to survive, by gremlins id. The lane is red when a
   mutant **not** on the list survives, and also when a listed mutant is
   now killed or gone, so the list cannot go stale.
3. The list only shrinks
   ([ADR-0010](./0010-gates-are-fixed-or-escalated-never-bypassed.md)). A
   new survivor is a test gap: it is killed with a test, or ticketed. A
   line is added only for an equivalent mutant, with its reason on the
   line, in a reviewed change. The initial list records the survivors on
   `main` when the lane was introduced.
4. Mutants not covered by any test are reported, not gated; coverage is
   the other tests' concern.
5. It is not a pull-request gate. The script runs locally with
   `make mutation` for anyone improving tests.

## Alternatives considered

- **A pull-request gate.** Rejected for now: code changes renumber
  mutant ids within a function, so unrelated pull requests would go red
  for list churn rather than real gaps.
- **A threshold on test efficacy.** Rejected: a percentage hides which
  gaps are new and lets a new one hide behind an old fix.
- **go-mutesting.** Rejected: unmaintained, and lacks the stable mutant
  ids and JSON report the list relies on.

## Consequences

- The 57 known gaps are visible and can be worked down one test at a
  time.
- Editing a function with listed survivors can renumber its mutant ids;
  the next weekly run reports the old ids as gone and the new ones as
  new, and the list is updated in one reviewed change.
- A red weekly run names the exact mutant and how to rerun it.
