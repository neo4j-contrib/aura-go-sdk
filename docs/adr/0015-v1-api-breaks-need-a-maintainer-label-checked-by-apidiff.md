---
type: adr
area: sdk
date: 2026-12-23
deciders: aura-go-sdk maintainers
name: 0015-v1-api-breaks-need-a-maintainer-label-checked-by-apidiff
status: accepted
tags:
  - api-stability
  - ci
title: v1 API breaks need a maintainer label, checked by apidiff
REFERENCES:
  - "[[adr/0005-a-golden-file-test-locks-the-exported-api-surface]]"
  - "[[adr/0008-v2beta1-surface-changes-are-expected-and-recorded-as-changed]]"
  - "[[adr/0010-gates-are-fixed-or-escalated-never-bypassed]]"
---

# ADR-0015: v1 API breaks need a maintainer label, checked by apidiff

## Context

The golden API test
([ADR-0005](./0005-a-golden-file-test-locks-the-exported-api-surface.md))
shows every surface change but cannot tell a compatible addition from a
break, and it is satisfied by regenerating the golden file. That is how a
merge-conflict fix removed `ProjectService.Delete` from the v2beta1
interface on `main` with every check green. Relate gates API breaks with
`cargo-semver-checks` and a maintainer label; Go's equivalent is
`apidiff` from `golang.org/x/exp`.

## Decision

1. An `API compatibility` workflow runs `apidiff` on every pull request,
   comparing each package's exported API with the pull request's base.
2. **v1 (`aura`):** an incompatible change fails the check unless the
   `api-break-approved` label is on the pull request, applied by a user
   account, after the last push. A push removes the label. The PR body and
   the governing ADR name the break.
3. **v2beta1:** every change, compatible or not, is listed in the job
   summary for the reviewer, and the job warns when the change comes with
   no changie fragment. It does not fail
   ([ADR-0008](./0008-v2beta1-surface-changes-are-expected-and-recorded-as-changed.md)).
4. Only a maintainer applies the label; an agent never does, even through
   the maintainer's account
   ([ADR-0010](./0010-gates-are-fixed-or-escalated-never-bypassed.md)).
5. The golden test stays: it shows the change in the diff, and `apidiff`
   judges it.

## Alternatives considered

- **`gorelease`.** Rejected for now: it compares against the latest
  released version and suggests the next version number, which suits a
  release step better than a per-pull-request check against the base.
- **Golden test alone.** Rejected: it cannot tell an addition from a
  removal, and regenerating it hides a removal.
- **Fail on v2beta1 removals too.** Rejected: beta removals are
  legitimate; showing them in the summary is what was missing.

## Consequences

- A v1 break cannot merge without a deliberate, visible human approval.
- A v2beta1 method that disappears is listed as removed in the summary
  instead of passing silently.
- The label cannot tell a maintainer from an agent acting through the
  maintainer's account; the rule against agents applying it covers that.
- The repository needs the `api-break-approved` label created once.
