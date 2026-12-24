---
type: adr
area: sdk
date: 2026-12-23
deciders: aura-go-sdk maintainers
name: 0014-ids-and-error-parsing-are-fuzzed
status: accepted
tags:
  - security
  - testing
title: IDs and error parsing are fuzzed
REFERENCES:
  - "[[adr/0010-gates-are-fixed-or-escalated-never-bypassed]]"
---

# ADR-0014: IDs and error parsing are fuzzed

## Context

Every id a caller supplies is spliced into a request path. The only
thing between caller input and the URL is ID validation, so an accepted
id that carried a `/`, `%` or `..` would let a caller (or input passed
through by a caller) reach a different endpoint. Error bodies come from
the API or from proxies in front of it, in any shape. Table tests cover
the cases someone thought of. Relate uses property testing and fuzzing
for the same reason; Go has native fuzzing in `go test`.

## Decision

1. `FuzzValidate` (`internal/utils`) holds, for every input: an id that
   passes validation is path-safe and has its documented shape (8
   characters, or a 36-character UUID); the v1 validators and the v2beta1
   constructors agree; and every single-resource path helper given an
   accepted leaf id yields exactly the expected number of segments. Each
   of these is a table, so it covers every constructor and helper.
2. `FuzzParseError` (`internal/api`) holds, for any body and status:
   the result is never nil, keeps the status, names it in `Error()`, and
   its `AllErrors` and `HasMultipleErrors` agree with its details.
3. The seed corpus of each target runs with every `go test`, so the
   properties gate every pull request on known inputs.
4. A weekly `Fuzz` workflow, also run on demand, fuzzes each target for
   five minutes. It is not a pull-request gate.
5. An input the fuzzer finds is committed under the target's
   `testdata/fuzz/` directory as a permanent regression seed, with the
   fix. Seeds are never deleted to make a run pass
   ([ADR-0010](./0010-gates-are-fixed-or-escalated-never-bypassed.md)).

## Alternatives considered

- **Fuzz on every pull request.** Rejected: fuzzing is open-ended and
  random, so a pull-request run would be slow and its result unrelated to
  the change; the seed corpus gives the fast, deterministic part.
- **More table tests.** Rejected: they cover only the cases written down;
  the path-safety property needs inputs nobody thought of.
- **Fuzz the JSON decoding of every response type.** Rejected for now:
  that tests `encoding/json` more than the SDK.

## Consequences

- The path-safety guarantee is stated and checked, not assumed from the
  regular expressions.
- A weekly red run is a real defect with a reproducing input attached.
- A new id type or path helper adds a case to `FuzzValidate`.
