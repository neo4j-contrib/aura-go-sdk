---
type: adr
area: v2beta1
date: 2026-11-11
deciders: aura-go-sdk maintainers
name: 0003-v2beta1-scope-is-one-flat-option-set-where-the-last-option-wins
status: accepted
tags:
  - api-shape
  - scoping
  - v2beta1
title: v2beta1 scope is one flat option set where the last option wins
REFERENCES:
  - "[[adr/0004-request-bodies-come-first-and-scope-options-trail]]"
---

# ADR-0003: v2beta1 scope is one flat option set where the last option wins

## Context

Every v2beta1 resource is reached through a fixed spine:
organization, project, instance, database, with backups, users and
invites as leaves. Most callers work inside one organization and project
for a whole session, but some need to address several. Early services each
took their own scope arguments in their own way. Recorded after the fact.

## Decision

1. One unexported scope type holds every spine and leaf id. It is set
   only through exported `ScopeOption` constructors: `WithOrg`,
   `WithProject`, `WithInstance`, `WithDatabase`, and one per leaf
   (`WithBackup`, `WithUser`, `WithInvite`).
2. Client-wide defaults (`WithDefaultOrg`, `WithDefaultProject`,
   `WithDefaultInstance`) set one default scope that every service copies.
   There is no per-service default.
3. Precedence: start from the client default; apply the call's options in
   order; the **last option wins**. An unset field inherits the default.
4. Each operation validates only the ids its resource needs, in spine
   order, and stops at the first missing or malformed one. Validation
   messages name the option that supplies the id.
5. Paths are built by the helpers in `internal/utils`, never by string
   concatenation in a service.
6. A new leaf id is a new field plus a new `WithXxx` option, not a second
   scoping mechanism.

## Alternatives considered

- **Positional id parameters, as in v1.** Rejected: deep resources would
  take four or five ids in every call, with no way to set them once.
- **A nested view layer**, such as `client.Instances(...).Databases(...)`.
  Prototyped and dropped: it doubles the API surface, every level needs
  its own type, and it still needs a way to override one level per call.
- **Per-service defaults.** Rejected: the same organization would have to
  be set on each of eight services.
- **First option wins.** Rejected: appending an override to a stored option
  slice would silently have no effect.

## Consequences

- With defaults set, the common call is short: `client.Databases.List(ctx)`.
- Callers can keep a `[]ScopeOption` and append to it per call.
- Every service test file carries default-scope, per-call-override and
  last-option-wins cases; the precedence order is part of the contract.
- Operations that take a request body put it first
  ([ADR-0004](./0004-request-bodies-come-first-and-scope-options-trail.md)).
