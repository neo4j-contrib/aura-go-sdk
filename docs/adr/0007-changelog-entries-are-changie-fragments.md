---
type: adr
area: process
date: 2025-11-19
deciders: aura-go-sdk maintainers
name: 0007-changelog-entries-are-changie-fragments
status: accepted
tags:
  - changelog
  - release
title: Changelog entries are changie fragments
---

# ADR-0007: Changelog entries are changie fragments

## Context

Pull requests that each edit the same unreleased section of
`CHANGELOG.md` conflict with one another, and the conflict grows with the
number of open pull requests. Parallel agent work makes that common.
Recorded after the fact.

## Decision

1. Each user-visible change adds one changie fragment under
   `.changes/unreleased/` in the same pull request, created with
   `changie new`.
2. The kinds are `Added` (a wholly new type, service or capability),
   `Changed` (a change to existing behaviour or surface) and `Fixed`.
3. `CHANGELOG.md` is written only by the release step, which batches the
   fragments into a version section.
4. Pull requests that touch only docs, CI or tests may skip the fragment
   with the `no-changelog` label.

## Alternatives considered

- **Edit `CHANGELOG.md` directly.** Rejected: constant merge conflicts.
- **Generate the changelog from commit messages.** Rejected: commit
  subjects are written for maintainers, not users, and cannot be curated.

## Consequences

- Fragments never conflict, so pull requests merge in any order.
- The changelog stays curated: an entry exists only when a user would
  notice the change.
