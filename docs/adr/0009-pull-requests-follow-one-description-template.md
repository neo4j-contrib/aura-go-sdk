---
type: adr
area: process
date: 2026-12-23
deciders: aura-go-sdk maintainers
name: 0009-pull-requests-follow-one-description-template
status: accepted
tags:
  - pull-requests
  - review
title: Pull requests follow one description template
REFERENCES:
  - "[[adr/0001-architecture-decisions-are-recorded-as-adrs]]"
  - "[[adr/0007-changelog-entries-are-changie-fragments]]"
---

# ADR-0009: Pull requests follow one description template

## Context

Pull requests here are written by people and by agents working the
backlog in parallel, and reviewed by people and by an automated review
round. Descriptions varied from one line to long narratives, and some
listed checks as passing that had not run. A reviewer could not tell
quickly what changed, why, or what evidence backed it.

## Decision

1. Every pull request description follows
   `.github/pull_request_template.md`: Summary, Why, Changes, User-facing
   impact, Example usage, Verification. User-facing impact and Example
   usage may be omitted when empty.
2. The title is a conventional-commit subject that matches the squashed
   commit, e.g. `feat(v2beta1): add InstanceService.Pause`.
3. **Why** links the governing ADR when one applies
   ([ADR-0001](./0001-architecture-decisions-are-recorded-as-adrs.md)).
4. **User-facing impact** decides the changelog: a user-facing change
   carries a changie fragment
   ([ADR-0007](./0007-changelog-entries-are-changie-fragments.md)); an
   internal one says "None". A surface change in the v1 root is called out
   here.
5. **Verification** lists only what actually ran, with the command.
6. The description describes the final diff and is updated after every
   fix round.
7. The guidance and a filled example live in `docs/pr-descriptions.md`.

## Alternatives considered

- **No template, reviewer asks.** Rejected: costs a review round each time
  and agents do not ask.
- **Relate's template verbatim.** Rejected: its sections for Rust surfaces,
  benchmarks and generated labels do not apply to a single Go module.

## Consequences

- Reviewers find the same information in the same place in every pull
  request.
- A false verification claim is a review finding in its own right.
- Agents can fill the description mechanically from the diff and the gate
  output.
