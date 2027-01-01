---
type: adr
area: process
date: 2026-12-23
deciders: aura-go-sdk maintainers
name: 0010-gates-are-fixed-or-escalated-never-bypassed
status: superseded
status_note: Superseded by ADR-0019, which lets agents apply no-changelog
tags:
  - agents
  - ci
  - review
title: Gates are fixed or escalated, never bypassed
REFERENCES:
  - "[[adr/0005-a-golden-file-test-locks-the-exported-api-surface]]"
---

# ADR-0010: Gates are fixed or escalated, never bypassed

## Context

Agents work most of the backlog. A failing check, a review finding or a
permission prompt is the main signal that keeps their work honest, and an
agent under pressure to finish can make any of them go away: regenerate
the golden file, widen an allow-list, apply an approval label, or route a
blocked command another way. The same review findings also recur across
pull requests, costing a review round each time.

## Decision

1. **A red gate is fixed or escalated.** Never merge over a failing
   required check. When it cannot be fixed in the change, stop and
   escalate to the human driver with the gate, the failure and the options.
2. **Allow-lists and baselines only shrink.** No entry is added, and no
   golden file regenerated
   ([ADR-0005](./0005-a-golden-file-test-locks-the-exported-api-surface.md)),
   only to make a check pass. An entry that is truly needed goes through a
   reviewed change that says why.
3. **Approval labels are human.** An agent never applies a label that
   grants an exception or approval, even through the maintainer's account.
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

- **Trust judgment case by case.** Rejected: the cases where bypassing
  looks reasonable are the ones the gates exist for.
- **Enforce every rule in CI.** Rejected for now: labels and permission
  blocks cannot be fully checked from inside CI; the rules are stated and
  reviewed instead, and mechanised where a check is cheap.

## Consequences

- Some work stops and waits for a human; that is the intended cost.
- Each new gate costs a clear failure message and a line in `AGENTS.md`.
- The rule set grows from observed findings, not speculation.

## Later references

- ADR-0019 supersedes this decision.
