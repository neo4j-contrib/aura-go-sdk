---
type: adr
area: sdk
date: 2026-12-31
deciders: aura-go-sdk maintainers
name: 0018-response-timestamps-are-time-values-decoded-by-one-parser
status: proposed
tags:
  - api-shape
  - timestamps
  - wire-behaviour
title: Response timestamps are time values decoded by one parser
REFERENCES:
  - "[[adr/0005-a-golden-file-test-locks-the-exported-api-surface]]"
  - "[[adr/0008-v2beta1-surface-changes-are-expected-and-recorded-as-changed]]"
  - "[[adr/0015-v1-api-breaks-need-a-maintainer-label-checked-by-apidiff]]"
---

# ADR-0018: Response timestamps are time values decoded by one parser

## Context

The Aura API does not send timestamps in one format. Most are RFC 3339, but
the v2beta1 IP filter `updated_at` arrives as an HTTP date
(`Fri, 21 Aug 2026 17:06:22 GMT`), although the spec describes RFC 3339.
Decoding it as RFC 3339 failed the whole call.

The SDK is not consistent either. Most response timestamps are time values,
but some v2beta1 fields hand the API's string to the caller, who has to find
out its format. Parsing is written separately for each type that needs it.

Test data built from the spec cannot show which format the live API sends.

## Decision

1. Every timestamp in a response is exposed as `time.Time`, or `*time.Time`
   when the API may omit it or send null. No new string timestamp fields.
2. One internal parser decodes every response timestamp. It accepts RFC 3339,
   with or without fractional seconds, and HTTP dates.
3. Decoded values are in UTC.
4. An empty string is treated as absent: nil, or the zero time. Any other
   value the parser does not recognise is an error that quotes the value.
5. A new format is supported by extending the parser, never by parsing in a
   service.
6. The existing v2beta1 string timestamps change type, recorded as `Changed`
   ([ADR-0008](./0008-v2beta1-surface-changes-are-expected-and-recorded-as-changed.md)).
7. v1 public field types do not change
   ([ADR-0015](./0015-v1-api-breaks-need-a-maintainer-label-checked-by-apidiff.md)).

## Alternatives considered

- **Expose RFC 3339 strings.** One format, but every caller still has to
  parse before comparing or doing arithmetic. Rejected: `time.Time` gives the
  same consistency and already marshals to RFC 3339.
- **Pass the API's strings through.** A decode can never fail on a timestamp.
  Rejected: the inconsistency of the API becomes the caller's problem.
- **An exported SDK time type.** It could keep the original text. Rejected:
  callers would have to convert it to use the standard library.
- **Leave unrecognised values as the zero time.** One odd field would not
  fail a call. Rejected: a zero date is easily mistaken for real data.
- **Fix each field as it fails.** Rejected: users find each failure first,
  and string fields stay as they are.

## Consequences

- Callers handle one type, whatever the API sends.
- v2beta1 users who read the string fields must update their code. The golden
  files show the change
  ([ADR-0005](./0005-a-golden-file-test-locks-the-exported-api-surface.md)).
- A format the parser does not know still fails the call. Each changed field
  should be checked against a live response, not only the spec.
- A v1 timestamp that arrives with a non-UTC offset is now returned in UTC:
  the same instant, printed differently.
- Contributors and reviewers must reject string timestamp fields and local
  parsing in new endpoints.
