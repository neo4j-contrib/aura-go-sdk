# Architecture decision records

This directory is the decision log for the Aura Go SDK. Each file records one
decision: what was decided, why, what else was considered and what follows
from it. Read it to find out why the SDK is the way it is. Add to it before
you change how the SDK works.

The format follows the ADR process used in [relatedb/relate](https://github.com/relatedb/relate),
trimmed to the size of this project. The rules below are checked by
`TestADRs` in [`internal/adrcheck`](../../internal/adrcheck), which runs as
part of `go test ./...`.

## When an ADR is needed

Write an ADR **before** the implementation for any decision about:

- the public API shape of `aura` or `v2beta1` (signatures, option model,
  error model, naming conventions that span services)
- package or module layout, and versioning
- dependencies (adding, replacing or removing one)
- wire behaviour (headers, retries, timeouts, authentication)
- repository process (gates, changelog, review, release)

Not ADR-worthy: adding one more endpoint that follows an existing ADR,
bug fixes, stylistic edits, anything trivially reversible.

## File name and form

`NNNN-short-kebab-slug.md` — a four-digit number, never reused, and a slug
that states the decision. One decision per file.

Every ADR starts with YAML frontmatter, keys in this order:

```yaml
---
type: adr
area: v2beta1
date: 2026-11-11
deciders: aura-go-sdk maintainers
name: 0003-short-kebab-slug
status: accepted
tags:
  - scoping
  - v2beta1
title: The decision in one line
REFERENCES:
  - "[[adr/0002-another-slug]]"
SUPERSEDES:
  - "[[adr/0001-replaced-slug]]"
---
```

| Key | Rule |
|---|---|
| `type` | always `adr` |
| `area` | one of `v1`, `v2beta1`, `sdk` (both packages or shared internals), `process` |
| `date` | `YYYY-MM-DD`, the day the decision was made |
| `deciders` | a role, never a person: `aura-go-sdk maintainers` |
| `name` | the file name without `.md` |
| `status` | `proposed`, `accepted`, `superseded` or `rejected` |
| `status_note` | optional; one line, e.g. what superseded it |
| `tags` | sorted, kebab-case, at least one |
| `title` | the decision in one line; matches the `# ADR-NNNN:` heading |
| `REFERENCES` | optional; every other ADR the body cites |
| `SUPERSEDES` | optional; the ADRs this one replaces |

`REFERENCES` and `SUPERSEDES` entries are `"[[adr/NNNN-slug]]"`, sorted,
and each must name an ADR in this directory. The frontmatter layout is
compatible with relate's markdown vault, so the log can be loaded as a
graph later.

The body has a level-one heading and four sections, in this order:

```markdown
# ADR-NNNN: The decision in one line

## Context
## Decision
## Alternatives considered
## Consequences
```

Each alternative ends with why it was rejected. Cite another ADR in the
body as `[ADR-NNNN](./NNNN-slug.md)`. Start from [`template.md`](./template.md).

## Status and immutability

- A new ADR that lands **alone**, ahead of its implementation, is
  `proposed`. The implementation PR flips it to `accepted`.
- An ADR that lands **in the same PR** as the code it governs lands
  `accepted`: the PR review is the agreement.
- An implementation PR merges only with its governing ADR `accepted`.
- An `accepted` ADR is not edited. A later change is a new ADR that lists
  the old one under `SUPERSEDES`; the old one's `status` becomes
  `superseded`, with a `status_note` naming its replacement, and it gains
  a `## Later references` section at the end. Those are the only edits an
  accepted ADR ever takes.
- A `rejected` ADR stays in the log so the question is not reopened
  without new information.

## Numbering

Take the next free number when the ADR text is written and lands in the
same change, never earlier to reserve one. Two open PRs can take the same
number; the second to merge renumbers (rename the file, fix `name`, the
heading and any references). `TestADRs` fails on a duplicate number.

## ADRs are public records

This repository is public. An ADR never carries:

- tracker references: no ticket ids (`ASDK-…`, `DEVSURF-…`) and no
  `linear.app` links. Describe the problem instead
- person names: use roles ("the maintainers")
- credentials, internal hosts or URLs, unreleased plans, or customer data

`TestADRs` rejects ticket ids and Linear links.

## Writing guidance

An ADR records the why and the shape of a decision, not the code.

- No code listings beyond a one-line call that shows an API shape; name the
  type or mechanism instead
- No file-by-file inventory of what changed; the diff is that record
- No history of how the change was built or reviewed
- Target **80 lines or fewer**; the hard limit, checked by `TestADRs`, is
  **150 lines**. Over it, cut detail; never split one decision in two to fit

## Index

| ADR | Decision | Status |
|---|---|---|
| [0001](./0001-architecture-decisions-are-recorded-as-adrs.md) | Architecture decisions are recorded as ADRs | accepted |
| [0002](./0002-v2beta1-is-a-sub-package-of-the-single-module.md) | v2beta1 is a sub-package of the single module | accepted |
| [0003](./0003-v2beta1-scope-is-one-flat-option-set-where-the-last-option-wins.md) | v2beta1 scope is one flat option set where the last option wins | accepted |
| [0004](./0004-request-bodies-come-first-and-scope-options-trail.md) | Request bodies come first and scope options trail | accepted |
| [0005](./0005-a-golden-file-test-locks-the-exported-api-surface.md) | A golden-file test locks the exported API surface | accepted |
| [0006](./0006-the-v2beta1-user-agent-carries-a-v2beta1-segment.md) | The v2beta1 User-Agent carries a v2beta1 segment | accepted |
| [0007](./0007-changelog-entries-are-changie-fragments.md) | Changelog entries are changie fragments | accepted |
| [0008](./0008-v2beta1-surface-changes-are-expected-and-recorded-as-changed.md) | v2beta1 surface changes are expected and recorded as Changed | accepted |
| [0009](./0009-pull-requests-follow-one-description-template.md) | Pull requests follow one description template | accepted |
| [0010](./0010-gates-are-fixed-or-escalated-never-bypassed.md) | Gates are fixed or escalated, never bypassed | superseded |
| [0011](./0011-ci-scans-for-vulnerabilities-licences-and-secrets.md) | CI scans for vulnerabilities, licences and secrets | accepted |
| [0012](./0012-a-wider-lint-set-and-code-shape-guards-run-in-ci.md) | A wider lint set and code-shape guards run in CI | accepted |
| [0013](./0013-documented-calls-are-runnable-example-tests.md) | Documented calls are runnable Example tests | accepted |
| [0014](./0014-ids-and-error-parsing-are-fuzzed.md) | IDs and error parsing are fuzzed | accepted |
| [0015](./0015-v1-api-breaks-need-a-maintainer-label-checked-by-apidiff.md) | v1 API breaks need a maintainer label, checked by apidiff | accepted |
| [0016](./0016-a-weekly-mutation-lane-gated-on-a-shrink-only-survivor-list.md) | A weekly mutation lane gated on a shrink-only survivor list | accepted |
| [0017](./0017-the-go-directive-names-a-patched-supported-release.md) | The go directive names a patched, supported release | accepted |

Add a row here in the same change that adds an ADR.
| [0019](./0019-agents-may-apply-the-no-changelog-label-and-no-other.md) | Gates are fixed or escalated, and agents apply only no-changelog | accepted |
