---
type: adr
area: process
date: 2027-01-01
deciders: aura-go-sdk maintainers
name: 0019-agents-may-apply-the-no-changelog-label-and-no-other
status: accepted
tags:
  - agents
  - ci
  - review
title: Gates are fixed or escalated, and agents apply only no-changelog
REFERENCES:
  - "[[adr/0005-a-golden-file-test-locks-the-exported-api-surface]]"
  - "[[adr/0010-gates-are-fixed-or-escalated-never-bypassed]]"
  - "[[adr/0015-v1-api-breaks-need-a-maintainer-label-checked-by-apidiff]]"
SUPERSEDES:
  - "[[adr/0010-gates-are-fixed-or-escalated-never-bypassed]]"
---

# ADR-0019: Gates are fixed or escalated, and agents apply only no-changelog

## Context

[ADR-0010](./0010-gates-are-fixed-or-escalated-never-bypassed.md) keeps
every approval and exception label for humans. One of them, `no-changelog`,
skips the changelog check for a pull request that touches only docs, CI or
tests. Whether that applies can be read from the diff, a wrong label is easy
to see and remove, and waiting for a human to add it stalls routine pull
requests.

The other rules of ADR-0010 still hold and are restated here.

## Decision

1. **A red gate is fixed or escalated.** Never merge over a failing
   required check. When it cannot be fixed in the change, stop and
   escalate to the human driver with the gate, the failure and the options.
2. **Allow-lists and baselines only shrink.** No entry is added, and no
   golden file regenerated
   ([ADR-0005](./0005-a-golden-file-test-locks-the-exported-api-surface.md)),
   only to make a check pass. An entry that is truly needed goes through a
   reviewed change that says why.
3. **Approval labels are human, with one exception.** An agent never applies
   a label that grants an exception or approval, even through the
   maintainer's account. The exception is `no-changelog`: an agent may apply
   it to a pull request it was asked to open or update, after checking that
   the whole diff touches only docs, CI or tests, and reports that it did.
4. **A blocked action is reported, not routed around.** When a permission
   prompt, classifier or hook blocks an action, the agent reports the
   block and waits for a decision. It does not retry the same action by
   another tool, a script or a subagent.
5. **A gate explains itself.** A new check prints the rule it enforces,
   how to fix a failure, and where to escalate. When the check is Go code,
   a test asserts that the message appears; when it is a CI step, a
   failure step prints it. A pull request that adds a gate also adds it to
   the gates list in `AGENTS.md`.
6. **Recurring findings become rules.** A review finding that recurs at
   least five times across at least three pull requests, with a general
   remedy, is proposed as a rule in `AGENTS.md` or, better, a lint or
   test. One-off findings stay review comments.
7. **Fix before merge:** blocker, critical, high and medium findings.
   Low findings and nits may be deferred to a tracked follow-up.

## Alternatives considered

- **Keep every label human.** Rejected: a routine docs pull request waits on
  a person for a check that does not apply to it.
- **Let agents apply every label.** Rejected: `api-break-approved`
  ([ADR-0015](./0015-v1-api-breaks-need-a-maintainer-label-checked-by-apidiff.md))
  is the human check on v1 breaks, and an agent could approve its own.
- **Have CI skip the changelog check by changed paths.** No label needed.
  Rejected for now: it changes a gate, where this only changes who may mark
  the exception.

## Consequences

- Agents can finish docs, CI and test pull requests without waiting for the
  label.
- Reviewers check that a `no-changelog` pull request has no user-visible
  change.
- Some work still stops and waits for a human; that is the intended cost.
