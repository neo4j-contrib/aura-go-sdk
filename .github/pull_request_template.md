<!--
Title: a conventional-commit subject matching the squashed commit,
e.g. "feat(v2beta1): add InstanceService.Pause". Guidance and a filled
example: docs/pr-descriptions.md. Delete sections marked optional when empty.
-->

## Summary

<!-- One or two sentences that stand alone: what this PR does. Start with the
classification: feature, fix, refactor, docs, test, ci or chore. -->

## Why

<!-- The problem or need. Link the governing ADR (docs/adr/NNNN-slug.md) when
the change follows or adds one. -->

## Changes

<!-- One bullet per change, naming the type, method or file area. -->

-

## User-facing impact

<!-- Optional. What a caller of the SDK sees: new or changed methods, options,
errors or behaviour. Say "None" for internal changes. A user-facing change
carries a changie fragment in .changes/unreleased/. Point out any surface
change in the v1 root explicitly. -->

## Example usage

<!-- Optional, only for user-facing changes: a minimal call. -->

```go
```

## Verification

<!-- Only what actually ran, with the command. Never list a check that did
not run; say what was skipped and why. -->

- [ ] `go build ./...`
- [ ] `go test -race ./... -timeout 120s`
- [ ] `golangci-lint run`
- [ ] golden API surface: unchanged / regenerated and reviewed
- [ ] ADR: none needed / follows ADR-NNNN / adds ADR-NNNN
