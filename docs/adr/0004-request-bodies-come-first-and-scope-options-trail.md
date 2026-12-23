---
type: adr
area: v2beta1
date: 2026-11-11
deciders: aura-go-sdk maintainers
name: 0004-request-bodies-come-first-and-scope-options-trail
status: accepted
tags:
  - api-shape
  - scoping
  - v2beta1
title: Request bodies come first and scope options trail
REFERENCES:
  - "[[adr/0003-v2beta1-scope-is-one-flat-option-set-where-the-last-option-wins]]"
---

# ADR-0004: Request bodies come first and scope options trail

## Context

Scope in v2beta1 is a variadic list of `ScopeOption` values
([ADR-0003](./0003-v2beta1-scope-is-one-flat-option-set-where-the-last-option-wins.md)).
Go allows only one variadic parameter, and it must come last. Operations
that create or change a resource also carry a typed request body, so the
signature has to put the body somewhere. Recorded after the fact.

## Decision

1. An operation with a typed request body takes it as the first parameter
   after the context: `Create(ctx, req, opts ...ScopeOption)`. This applies
   to `Create`, `Add`, `Update` and `UpdateRole` and any future
   body-carrying operation.
2. A nil body is rejected before scope is resolved or any id is validated.
3. Operations without a body take only `ctx, opts ...ScopeOption`.
4. A single required value that is not an id, and not a body (for example
   a timestamp), is a positional parameter before the options. It is never
   folded into the scope.

## Alternatives considered

- **Body as a `ScopeOption`-like option.** Rejected: the body is required
  and typed per operation; an option cannot enforce either at compile time.
- **Body after the options in a struct.** Rejected: it would need a
  parameter struct per operation and break the uniform variadic tail.

## Consequences

- Every operation reads the same way: what to send, then where to send it.
- A body-carrying operation's tests include a body-first call with a
  default scope.
- Adding a body to an existing operation is a signature change and goes
  through the golden API test.
