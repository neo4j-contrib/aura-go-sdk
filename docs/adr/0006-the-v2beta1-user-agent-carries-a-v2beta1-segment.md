---
type: adr
area: v2beta1
date: 2026-11-11
deciders: aura-go-sdk maintainers
name: 0006-the-v2beta1-user-agent-carries-a-v2beta1-segment
status: accepted
tags:
  - telemetry
  - v2beta1
title: The v2beta1 User-Agent carries a v2beta1 segment
---

# ADR-0006: The v2beta1 User-Agent carries a v2beta1 segment

## Context

One process can use both the v1 and the v2beta1 clients, and both are
built from the same release, so they report the same version. Server-side
telemetry identifies SDK traffic by User-Agent. With identical headers it
cannot tell how much traffic uses the beta API. Recorded after the fact.

## Decision

1. The v1 client's default User-Agent is `aura-go-sdk/<version>`.
2. The v2beta1 client's default User-Agent is
   `aura-go-sdk/v2beta1/<version>`.
3. Both clients let a caller override the User-Agent with an option; the
   segment is only part of the default.
4. A change to either format is made to both clients in the same change.

## Alternatives considered

- **A separate header for the API version.** Rejected: existing telemetry
  reads the User-Agent, and the request path already carries the API
  version.
- **The same User-Agent for both.** Rejected: beta adoption could not be
  measured.

## Consequences

- Beta usage is measurable without collecting anything new.
- Tools that parse the User-Agent must accept the extra segment.
