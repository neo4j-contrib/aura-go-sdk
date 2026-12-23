# Pull request descriptions

Every pull request uses the template in
[`.github/pull_request_template.md`](../.github/pull_request_template.md)
([ADR-0009](adr/0009-pull-requests-follow-one-description-template.md)).
The description is for the reviewer: what changed, why, and the evidence
that it works.

## Title

A conventional-commit subject that matches the squashed commit:
`<type>(<scope>): <imperative summary>`.

- Types: `feat`, `fix`, `refactor`, `docs`, `test`, `ci`, `chore`
- Scope: `v2beta1`, `v1`, `adr`, `ci`, or a package name; omit when the
  change is repository-wide
- Example: `feat(v2beta1): add InstanceService.Pause`

## Body sections

| Section | Content |
|---|---|
| **Summary** | One or two sentences that stand alone. Lead with the classification. |
| **Why** | The problem or need. Link the governing ADR. |
| **Changes** | One bullet per change, naming the type, method or area. |
| **User-facing impact** | Optional. What an SDK caller sees. "None" for internal changes. A user-facing change carries a changie fragment. A surface change in the v1 root is called out. |
| **Example usage** | Optional. A minimal Go call, only for user-facing changes. |
| **Verification** | Only what actually ran, with the command. |

## Filled example

```markdown
## Summary

Feature: adds `InstanceService.Pause` to v2beta1.

## Why

The v2beta1 instance actions endpoints had no SDK method for pausing an
instance. Follows ADR-0003 and ADR-0004.

## Changes

- `InstanceService.Pause(ctx, opts ...ScopeOption)` in `v2beta1/instances.go`
- `utils.InstancePausePath` path helper
- Tests: success, invalid ids, not found, auth error, context timeout,
  default scope, per-call override, last option wins

## User-facing impact

New method `client.Instances.Pause`. Interface addition, recorded as
`Changed` per ADR-0008.

## Example usage

    resp, err := client.Instances.Pause(ctx, v2beta1.WithInstance(id))

## Verification

- `go test -race ./... -timeout 120s`: pass
- `golangci-lint run`: 0 issues
- golden API surface regenerated; diff adds one interface method
```

## Rules of thumb

- **Bullets, not essays.** Every sentence earns its place.
- **Evidence over adjectives.** Commands, counts and numbers, not "much
  better".
- **Honest verification.** Never list a check that did not run. An
  unchecked box is fine; a false tick is not.
- **Describe the final diff.** After each fix round, re-read the
  description and update it to match the code as it now stands.
- **Agent-authored descriptions** end with one attribution line.
