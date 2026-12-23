---
type: adr
area: v2beta1
date: 2026-06-17
deciders: aura-go-sdk maintainers
name: 0002-v2beta1-is-a-sub-package-of-the-single-module
status: accepted
tags:
  - modules
  - v2beta1
  - versioning
title: v2beta1 is a sub-package of the single module
REFERENCES:
  - "[[adr/0005-a-golden-file-test-locks-the-exported-api-surface]]"
---

# ADR-0002: v2beta1 is a sub-package of the single module

## Context

The Aura API has a stable v1 and a beta v2 (`v2beta1`) whose resource model
differs: every v2 resource hangs off an organization and project spine. The
SDK needs to serve both while v2 is in beta, and users of v1 must not be
disturbed. Recorded after the fact; the decision dates from the first
v2beta1 release.

## Decision

1. `v2beta1` is a sub-package of the one module
   `github.com/neo4j-contrib/aura-go-sdk`, with no `go.mod` of its own. It
   builds and tests with the same `go build ./...` and `go test ./...`.
2. It is imported as `v2beta1 "github.com/neo4j-contrib/aura-go-sdk/v2beta1"`
   and has its own client, options and services; it shares only
   `internal/` packages with the v1 root.
3. A future **stable** v2 is a separate major-version module, not a path
   suffix of this one and not this sub-package renamed.

## Alternatives considered

- **A separate `v2beta1/go.mod`.** Rejected: two modules to version, tag and
  release in step, and `internal/` packages could no longer be shared.
- **A `/v2` module path now.** Rejected: Go's major-version suffix promises
  a stable API, which a beta cannot give.
- **Add v2 calls to the v1 root package.** Rejected: the two resource models
  differ, and mixing them would make every v1 type ambiguous.

## Consequences

- One release tag versions both packages; a beta change ships in the same
  release as v1 fixes.
- v1 users are unaffected by v2beta1 churn, which is tracked separately in
  the golden API test ([ADR-0005](./0005-a-golden-file-test-locks-the-exported-api-surface.md)).
- Shared helpers live under `internal/` and serve both packages.
