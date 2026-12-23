---
type: adr
area: v2beta1
date: 2026-11-11
deciders: aura-go-sdk maintainers
name: 0008-v2beta1-surface-changes-are-expected-and-recorded-as-changed
status: accepted
tags:
  - api-stability
  - changelog
  - v2beta1
title: v2beta1 surface changes are expected and recorded as Changed
REFERENCES:
  - "[[adr/0002-v2beta1-is-a-sub-package-of-the-single-module]]"
  - "[[adr/0005-a-golden-file-test-locks-the-exported-api-surface]]"
  - "[[adr/0007-changelog-entries-are-changie-fragments]]"
---

# ADR-0008: v2beta1 surface changes are expected and recorded as Changed

## Context

`v2beta1` targets a beta API
([ADR-0002](./0002-v2beta1-is-a-sub-package-of-the-single-module.md)), so
its surface changes often while the backlog of missing endpoints is
worked through. Calling each change "breaking" adds alarm without
information, but the changes still need recording. The v1 root makes a
compatibility promise that `v2beta1` does not. Recorded after the fact.

## Decision

1. In `v2beta1`, adding, renaming or removing an interface method, changing
   a signature, or any other exported-surface change is expected. It is
   recorded as a changie fragment of kind `Changed`
   ([ADR-0007](./0007-changelog-entries-are-changie-fragments.md)), with the
   body prefixed `v2beta1: `, and without "breaking" wording.
2. A wholly new type or service in `v2beta1` is `Added`.
3. In the v1 root, a surface change that breaks callers is not routine: it
   needs explicit maintainer approval and its own pull request.
4. Both packages' changes are visible through the golden API test
   ([ADR-0005](./0005-a-golden-file-test-locks-the-exported-api-surface.md)).

## Alternatives considered

- **Treat v2beta1 like v1.** Rejected: every endpoint addition would need a
  break approval, which stalls a beta for no user benefit.
- **Record nothing for beta changes.** Rejected: beta users still need to
  know what moved between releases.

## Consequences

- Beta users read the `Changed` entries prefixed `v2beta1:` to see what
  moved.
- When v2 becomes stable, this ADR is superseded by the stable package's
  compatibility rules.
