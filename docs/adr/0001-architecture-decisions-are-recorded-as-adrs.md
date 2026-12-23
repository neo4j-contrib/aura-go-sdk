---
type: adr
area: process
date: 2026-12-23
deciders: aura-go-sdk maintainers
name: 0001-architecture-decisions-are-recorded-as-adrs
status: accepted
tags:
  - adr-process
  - docs
title: Architecture decisions are recorded as ADRs
---

# ADR-0001: Architecture decisions are recorded as ADRs

## Context

The SDK's design decisions lived in prose in `AGENTS.md` (the v2beta1
design contract, the scoping precedence rules, the golden test) and in pull
request threads. That prose states the rules but not why they were chosen
or what was rejected, so each new contributor, human or agent, can reopen a
settled question. Agents implementing backlog items in parallel need a
stable, checkable record to work against.

## Decision

1. Decisions about public API shape, package layout and versioning,
   dependencies, wire behaviour and repository process are recorded as
   architecture decision records in `docs/adr/`, **before** the
   implementation lands or in the same pull request.
2. The format, statuses, numbering, public-record rules and writing
   guidance are those in `docs/adr/README.md`, adapted from the process
   used by relatedb/relate.
3. Accepted ADRs are immutable; a change of mind is a new ADR that
   supersedes the old one.
4. An implementation change merges only with its governing ADR accepted.
5. A Go test (`TestADRs`, in `internal/adrcheck`) checks the mechanical
   rules — file names, unique numbers, frontmatter, section order, links,
   length, and the absence of tracker references — as part of
   `go test ./...`.
6. `AGENTS.md` keeps the operational how-to and points to the ADRs for the
   why. Where it restates a rule for convenience and the two disagree, the
   accepted ADR wins and `AGENTS.md` is corrected.

## Alternatives considered

- **Keep decisions in `AGENTS.md`.** Rejected: it mixes rules with
  instructions, records no rejected alternatives, and edits silently
  rewrite history.
- **Relate's full process**, with numbers claimed from a shared counter
  branch and the log queried through the relate CLI. Rejected for now: the
  decision rate here is low enough that a duplicate-number check and a
  renumber on merge cost less than the claiming machinery.
- **Check the rules with a script in another language.** Rejected: a Go
  test runs with the existing `go test` gate and adds no toolchain.

## Consequences

- A pull request that changes API shape or process carries an ADR, and
  reviewers ask for one when it is missing.
- The existing design contract is backfilled as ADRs 0002 to 0008.
- Ticket ids move out of the decision log; the log is safe to read
  publicly.
