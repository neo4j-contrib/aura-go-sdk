// Package adrcheck validates the architecture decision records in docs/adr
// against the rules in docs/adr/README.md (ADR-0001).
//
// It is run by TestADRs as part of go test ./...; it has no exported use
// outside this repository.
package adrcheck

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
)

// MaxLines is the hard line limit for one ADR file.
const MaxLines = 150

// Finding is one rule violation in one file.
type Finding struct {
	File string // file name within the ADR directory
	Rule string // short rule id, e.g. "frontmatter-order"
	Msg  string // what is wrong and how to fix it
}

func (f Finding) String() string {
	return fmt.Sprintf("%s: [%s] %s", f.File, f.Rule, f.Msg)
}

// Files in the ADR directory that are not ADRs.
var nonADRFiles = map[string]bool{"README.md": true, "template.md": true}

var (
	fileNameRE = regexp.MustCompile(`^([0-9]{4})-[a-z0-9]+(-[a-z0-9]+)*\.md$`)
	kebabRE    = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	edgeRE     = regexp.MustCompile(`^"\[\[adr/([0-9]{4}-[a-z0-9-]+)\]\]"$`)
	bodyLinkRE = regexp.MustCompile(`\]\(\./([0-9]{4}-[a-z0-9-]+)\.md\)`)
	// Tracker references never appear in an ADR: it is a public record.
	trackerRE = regexp.MustCompile(`\b(ASDK|DEVSURF)-[0-9]+\b|linear\.app`)
)

// keyOrder is the canonical frontmatter key order. Optional keys may be
// absent, but present keys must appear in this order.
var keyOrder = []string{
	"type", "area", "date", "deciders", "name", "status", "status_note",
	"tags", "title", "REFERENCES", "SUPERSEDES",
}

var requiredKeys = []string{"type", "area", "date", "deciders", "name", "status", "tags", "title"}

var listKeys = map[string]bool{"tags": true, "REFERENCES": true, "SUPERSEDES": true}

var (
	areas    = []string{"process", "sdk", "v1", "v2beta1"}
	statuses = []string{"accepted", "proposed", "rejected", "superseded"}
	sections = []string{"Context", "Decision", "Alternatives considered", "Consequences"}
)

// laterReferences is the one section allowed after Consequences.
const laterReferences = "Later references"

type adr struct {
	file    string
	number  string
	stem    string
	keys    []string            // frontmatter keys in file order
	scalars map[string]string   // scalar values
	lists   map[string][]string // list values
	body    []string            // lines after the frontmatter
	lines   int
	raw     string
}

// CheckDir checks every ADR in dir and returns the findings, sorted by file.
// An error is returned only when dir cannot be read.
func CheckDir(dir string) ([]Finding, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var findings []Finding
	add := func(file, rule, format string, args ...any) {
		findings = append(findings, Finding{File: file, Rule: rule, Msg: fmt.Sprintf(format, args...)})
	}

	adrs := map[string]*adr{} // by stem
	byNumber := map[string][]string{}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || nonADRFiles[name] {
			continue
		}
		m := fileNameRE.FindStringSubmatch(name)
		if m == nil {
			add(name, "file-name", "name the file NNNN-short-kebab-slug.md (four digits, lower-case kebab slug)")
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		a, perr := parse(name, m[1], string(data))
		if perr != "" {
			add(name, "frontmatter", "%s", perr)
			continue
		}
		adrs[a.stem] = a
		byNumber[a.number] = append(byNumber[a.number], name)
	}

	for num, files := range byNumber {
		if len(files) > 1 {
			sort.Strings(files)
			for _, f := range files {
				add(f, "duplicate-number", "number %s is used by %s; the later PR renumbers its ADR to the next free number", num, strings.Join(files, ", "))
			}
		}
	}

	for _, a := range adrs {
		checkOne(a, adrs, add)
	}

	sort.SliceStable(findings, func(i, j int) bool {
		if findings[i].File != findings[j].File {
			return findings[i].File < findings[j].File
		}
		return findings[i].Rule < findings[j].Rule
	})
	return findings, nil
}

// parse splits the frontmatter from the body. It returns a non-empty
// message when the frontmatter cannot be read at all.
func parse(file, number, raw string) (*adr, string) {
	lines := strings.Split(strings.TrimRight(raw, "\n"), "\n")
	if len(lines) == 0 || lines[0] != "---" {
		return nil, "the file must start with a '---' YAML frontmatter block"
	}
	end := slices.Index(lines[1:], "---")
	if end < 0 {
		return nil, "the frontmatter block is not closed with '---'"
	}
	end++ // index into lines

	a := &adr{
		file:    file,
		number:  number,
		stem:    strings.TrimSuffix(file, ".md"),
		scalars: map[string]string{},
		lists:   map[string][]string{},
		body:    lines[end+1:],
		lines:   len(lines),
		raw:     raw,
	}
	current := ""
	for _, l := range lines[1:end] {
		switch {
		case strings.HasPrefix(l, "  - "):
			if current == "" || !listKeys[current] {
				return nil, fmt.Sprintf("list item %q is not under a list key (tags, REFERENCES, SUPERSEDES)", l)
			}
			a.lists[current] = append(a.lists[current], strings.TrimPrefix(l, "  - "))
		case strings.Contains(l, ":"):
			k, v, _ := strings.Cut(l, ":")
			v = strings.TrimSpace(v)
			if slices.Contains(a.keys, k) {
				return nil, fmt.Sprintf("key %q appears twice", k)
			}
			a.keys = append(a.keys, k)
			current = k
			if listKeys[k] {
				if v != "" {
					return nil, fmt.Sprintf("%s is a list: put each entry on its own '  - ' line", k)
				}
			} else {
				a.scalars[k] = v
			}
		default:
			return nil, fmt.Sprintf("cannot read frontmatter line %q", l)
		}
	}
	return a, ""
}

func checkOne(a *adr, all map[string]*adr, add func(file, rule, format string, args ...any)) {
	f := a.file

	// Keys: known, required, in canonical order.
	pos := -1
	for _, k := range a.keys {
		i := slices.Index(keyOrder, k)
		if i < 0 {
			add(f, "frontmatter-key", "unknown key %q; allowed keys are %s", k, strings.Join(keyOrder, ", "))
			continue
		}
		if i < pos {
			add(f, "frontmatter-order", "key %q is out of order; the order is %s", k, strings.Join(keyOrder, ", "))
		}
		pos = max(pos, i)
	}
	for _, k := range requiredKeys {
		if !slices.Contains(a.keys, k) {
			add(f, "frontmatter-missing", "required key %q is missing", k)
		}
	}

	// Scalar values.
	if v, ok := a.scalars["type"]; ok && v != "adr" {
		add(f, "type", "type must be 'adr', not %q", v)
	}
	if v, ok := a.scalars["area"]; ok && !slices.Contains(areas, v) {
		add(f, "area", "area %q must be one of %s", v, strings.Join(areas, ", "))
	}
	if v, ok := a.scalars["date"]; ok {
		if _, err := time.Parse(time.DateOnly, v); err != nil {
			add(f, "date", "date %q must be YYYY-MM-DD", v)
		}
	}
	if v, ok := a.scalars["deciders"]; ok && v == "" {
		add(f, "deciders", "deciders must name a role, e.g. 'aura-go-sdk maintainers'")
	}
	if v, ok := a.scalars["name"]; ok && v != a.stem {
		add(f, "name", "name %q must equal the file name without .md (%q)", v, a.stem)
	}
	status := a.scalars["status"]
	if _, ok := a.scalars["status"]; ok && !slices.Contains(statuses, status) {
		add(f, "status", "status %q must be one of %s", status, strings.Join(statuses, ", "))
	}
	if status == "superseded" && a.scalars["status_note"] == "" {
		add(f, "status-note", "a superseded ADR needs a status_note naming the ADR that replaced it")
	}
	if _, ok := a.scalars["title"]; ok && a.scalars["title"] == "" {
		add(f, "title", "title must state the decision in one line")
	}

	// Tags: present, kebab-case, sorted, unique.
	if slices.Contains(a.keys, "tags") {
		tags := a.lists["tags"]
		if len(tags) == 0 {
			add(f, "tags", "give at least one tag")
		}
		for _, t := range tags {
			if !kebabRE.MatchString(t) {
				add(f, "tags", "tag %q must be lower-case kebab-case", t)
			}
		}
		if !slices.IsSorted(tags) || len(slices.Compact(slices.Clone(tags))) != len(tags) {
			add(f, "tags", "sort the tags and remove duplicates")
		}
	}

	// Edges: format, sorted, unique, target exists.
	edges := map[string]bool{}
	for _, key := range []string{"REFERENCES", "SUPERSEDES"} {
		var targets []string
		for _, e := range a.lists[key] {
			m := edgeRE.FindStringSubmatch(e)
			if m == nil {
				add(f, "edge-format", "%s entry %s must be written \"[[adr/NNNN-slug]]\" in double quotes", key, e)
				continue
			}
			targets = append(targets, m[1])
			edges[m[1]] = true
			target, ok := all[m[1]]
			switch {
			case !ok:
				add(f, "edge-target", "%s names %s, which is not an ADR in docs/adr", key, m[1])
			case key == "SUPERSEDES" && target.scalars["status"] != "superseded":
				add(f, "supersede-status", "this ADR supersedes %s, so set that ADR's status to superseded with a status_note", m[1])
			}
		}
		if !slices.IsSorted(targets) || len(slices.Compact(slices.Clone(targets))) != len(targets) {
			add(f, "edge-order", "sort the %s entries by number and remove duplicates", key)
		}
	}
	if len(a.lists["REFERENCES"]) == 0 && slices.Contains(a.keys, "REFERENCES") {
		add(f, "edge-format", "REFERENCES is empty: remove the key")
	}
	if len(a.lists["SUPERSEDES"]) == 0 && slices.Contains(a.keys, "SUPERSEDES") {
		add(f, "edge-format", "SUPERSEDES is empty: remove the key")
	}

	// Body: heading, sections, links.
	checkBody(a, all, edges, add)

	if a.lines > MaxLines {
		add(f, "length", "the ADR is %d lines; the limit is %d (target 80): cut detail, do not split the decision", a.lines, MaxLines)
	}
	for i, l := range strings.Split(a.raw, "\n") {
		if m := trackerRE.FindString(l); m != "" {
			add(f, "public-record", "line %d carries the tracker reference %q; ADRs are public records, describe the problem instead", i+1, m)
		}
	}
}

func checkBody(a *adr, all map[string]*adr, edges map[string]bool, add func(file, rule, format string, args ...any)) {
	f := a.file
	var h1s, h2s []string
	inFence := false
	for _, l := range a.body {
		if strings.HasPrefix(l, "```") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		switch {
		case strings.HasPrefix(l, "# "):
			h1s = append(h1s, strings.TrimPrefix(l, "# "))
		case strings.HasPrefix(l, "## "):
			h2s = append(h2s, strings.TrimPrefix(l, "## "))
		}
		for _, m := range bodyLinkRE.FindAllStringSubmatch(l, -1) {
			if _, ok := all[m[1]]; !ok {
				add(f, "link-target", "the body links to %s, which is not an ADR in docs/adr", m[1])
			} else if !edges[m[1]] {
				add(f, "link-edge", "the body cites %s: add \"[[adr/%s]]\" under REFERENCES (or SUPERSEDES)", m[1], m[1])
			}
		}
	}

	want := fmt.Sprintf("ADR-%s: %s", a.number, a.scalars["title"])
	if len(h1s) != 1 || h1s[0] != want {
		add(f, "heading", "the body needs exactly one level-one heading, '# %s'", want)
	}

	got := h2s
	if n := len(got); n > 0 && got[n-1] == laterReferences {
		got = got[:n-1]
	}
	if !slices.Equal(got, sections) {
		add(f, "sections", "the level-two headings must be %s, in that order (plus an optional final '## %s'); found %s",
			quoteAll(sections), laterReferences, quoteAll(h2s))
	}
}

func quoteAll(ss []string) string {
	q := make([]string, len(ss))
	for i, s := range ss {
		q[i] = "'" + s + "'"
	}
	return "[" + strings.Join(q, ", ") + "]"
}
