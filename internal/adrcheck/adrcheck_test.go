package adrcheck

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestADRs checks the repository's decision log, docs/adr, against the
// rules in docs/adr/README.md (ADR-0001).
func TestADRs(t *testing.T) {
	findings, err := CheckDir(filepath.Join("..", "..", "docs", "adr"))
	if err != nil {
		t.Fatalf("reading docs/adr: %v", err)
	}
	for _, f := range findings {
		t.Errorf("docs/adr/%s", f)
	}
	if len(findings) > 0 {
		t.Log("Rules: docs/adr/README.md. Fix the ADR, never the check. " +
			"If a rule itself is wrong, change the README and this checker together " +
			"in a reviewed pull request (ADR-0001).")
	}
}

const goodA = `---
type: adr
area: v2beta1
date: 2026-11-11
deciders: aura-go-sdk maintainers
name: 0001-first-decision
status: accepted
tags:
  - api-shape
  - scoping
title: First decision
---

# ADR-0001: First decision

## Context

Some context.

## Decision

Decided.

## Alternatives considered

- **Other.** Rejected: worse.

## Consequences

Fine.
`

const goodB = `---
type: adr
area: process
date: 2026-12-01
deciders: aura-go-sdk maintainers
name: 0002-second-decision
status: proposed
tags:
  - docs
title: Second decision
REFERENCES:
  - "[[adr/0001-first-decision]]"
---

# ADR-0002: Second decision

## Context

Builds on [ADR-0001](./0001-first-decision.md).

## Decision

Decided.

` + "```markdown\n# Not a heading\n## Nor this\n```\n" + `
## Alternatives considered

- None. Rejected: n/a.

## Consequences

Fine.
`

func writeDir(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestCheckDir_Valid(t *testing.T) {
	dir := writeDir(t, map[string]string{
		"0001-first-decision.md":  goodA,
		"0002-second-decision.md": goodB,
		"README.md":               "# not an ADR\n",
		"template.md":             "# not an ADR either\n",
	})
	findings, err := CheckDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range findings {
		t.Errorf("unexpected finding: %s", f)
	}
}

func TestCheckDir_MissingDir(t *testing.T) {
	if _, err := CheckDir(filepath.Join(t.TempDir(), "nope")); err == nil {
		t.Fatal("expected an error for a missing directory")
	}
}

// TestCheckDir_Rules mutates a valid ADR and asserts the rule that fires.
func TestCheckDir_Rules(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		rule  string
	}{
		{"bad file name", map[string]string{"1-First.md": goodA}, "file-name"},
		{"no frontmatter", map[string]string{"0001-first-decision.md": "# ADR-0001: x\n"}, "frontmatter"},
		{"unclosed frontmatter", map[string]string{"0001-first-decision.md": "---\ntype: adr\n"}, "frontmatter"},
		{"duplicate key", map[string]string{"0001-first-decision.md": strings.Replace(goodA, "type: adr\n", "type: adr\ntype: adr\n", 1)}, "frontmatter"},
		{"duplicate number", map[string]string{
			"0001-first-decision.md": goodA,
			"0001-other-decision.md": strings.ReplaceAll(goodA, "0001-first-decision", "0001-other-decision"),
		}, "duplicate-number"},
		{"unknown key", map[string]string{"0001-first-decision.md": strings.Replace(goodA, "status: accepted\n", "status: accepted\nowner: x\n", 1)}, "frontmatter-key"},
		{"key order", map[string]string{"0001-first-decision.md": strings.Replace(
			strings.Replace(goodA, "type: adr\n", "", 1), "area: v2beta1\n", "area: v2beta1\ntype: adr\n", 1)}, "frontmatter-order"},
		{"missing key", map[string]string{"0001-first-decision.md": strings.Replace(goodA, "deciders: aura-go-sdk maintainers\n", "", 1)}, "frontmatter-missing"},
		{"bad type", map[string]string{"0001-first-decision.md": strings.Replace(goodA, "type: adr", "type: rfc", 1)}, "type"},
		{"bad area", map[string]string{"0001-first-decision.md": strings.Replace(goodA, "area: v2beta1", "area: engine", 1)}, "area"},
		{"bad date", map[string]string{"0001-first-decision.md": strings.Replace(goodA, "2026-11-11", "11/11/2026", 1)}, "date"},
		{"empty deciders", map[string]string{"0001-first-decision.md": strings.Replace(goodA, "deciders: aura-go-sdk maintainers", "deciders:", 1)}, "deciders"},
		{"name mismatch", map[string]string{"0001-first-decision.md": strings.Replace(goodA, "name: 0001-first-decision", "name: 0001-other", 1)}, "name"},
		{"bad status", map[string]string{"0001-first-decision.md": strings.Replace(goodA, "status: accepted", "status: done", 1)}, "status"},
		{"superseded without note", map[string]string{"0001-first-decision.md": strings.Replace(goodA, "status: accepted", "status: superseded", 1)}, "status-note"},
		{"unsorted tags", map[string]string{"0001-first-decision.md": strings.Replace(goodA, "  - api-shape\n  - scoping\n", "  - scoping\n  - api-shape\n", 1)}, "tags"},
		{"non-kebab tag", map[string]string{"0001-first-decision.md": strings.Replace(goodA, "  - api-shape\n", "  - API_Shape\n", 1)}, "tags"},
		{"edge format", map[string]string{
			"0001-first-decision.md":  goodA,
			"0002-second-decision.md": strings.Replace(goodB, `"[[adr/0001-first-decision]]"`, `adr/0001-first-decision`, 1),
		}, "edge-format"},
		{"edge target missing", map[string]string{"0002-second-decision.md": goodB}, "edge-target"},
		{"supersede status", map[string]string{
			"0001-first-decision.md":  goodA,
			"0002-second-decision.md": strings.Replace(goodB, "REFERENCES:", "SUPERSEDES:", 1),
		}, "supersede-status"},
		{"body link without edge", map[string]string{
			"0001-first-decision.md":  goodA,
			"0002-second-decision.md": strings.Replace(goodB, "REFERENCES:\n  - \"[[adr/0001-first-decision]]\"\n", "", 1),
		}, "link-edge"},
		{"heading mismatch", map[string]string{"0001-first-decision.md": strings.Replace(goodA, "# ADR-0001: First decision", "# First decision", 1)}, "heading"},
		{"section order", map[string]string{"0001-first-decision.md": strings.Replace(goodA, "## Context", "## Background", 1)}, "sections"},
		{"too long", map[string]string{"0001-first-decision.md": goodA + strings.Repeat("filler\n", MaxLines)}, "length"},
		{"ticket id", map[string]string{"0001-first-decision.md": strings.Replace(goodA, "Some context.", "Fixes ASDK-49.", 1)}, "public-record"},
		{"linear link", map[string]string{"0001-first-decision.md": strings.Replace(goodA, "Some context.", "See https://linear.app/x.", 1)}, "public-record"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			findings, err := CheckDir(writeDir(t, tt.files))
			if err != nil {
				t.Fatal(err)
			}
			if !slices.ContainsFunc(findings, func(f Finding) bool { return f.Rule == tt.rule }) {
				t.Errorf("expected a %q finding, got %v", tt.rule, findings)
			}
		})
	}
}

func TestCheckDir_LaterReferencesAllowed(t *testing.T) {
	superseded := strings.Replace(goodA, "status: accepted\n", "status: superseded\nstatus_note: by ADR-0002\n", 1) +
		"\n## Later references\n\nSuperseded by [ADR-0002](./0002-second-decision.md).\n"
	// A Later references link is a body link, so it needs an edge too.
	superseded = strings.Replace(superseded, "title: First decision\n",
		"title: First decision\nREFERENCES:\n  - \"[[adr/0002-second-decision]]\"\n", 1)
	dir := writeDir(t, map[string]string{
		"0001-first-decision.md":  superseded,
		"0002-second-decision.md": strings.Replace(goodB, "REFERENCES:", "SUPERSEDES:", 1),
	})
	findings, err := CheckDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range findings {
		t.Errorf("unexpected finding: %s", f)
	}
}

// A file with unreadable frontmatter is reported once, for itself, and still
// resolves as an edge target for the ADRs that cite it.
func TestCheckDir_MalformedTargetStillResolves(t *testing.T) {
	findings, err := CheckDir(writeDir(t, map[string]string{
		"0001-first-decision.md":  "no frontmatter here\n",
		"0002-second-decision.md": goodB,
	}))
	if err != nil {
		t.Fatal(err)
	}
	want := []Finding{{File: "0001-first-decision.md", Rule: "frontmatter"}}
	if len(findings) != 1 || findings[0].File != want[0].File || findings[0].Rule != want[0].Rule {
		t.Errorf("got %v, want only %v", findings, want)
	}
}
