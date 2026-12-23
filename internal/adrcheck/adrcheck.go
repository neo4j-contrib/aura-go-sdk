// Package adrcheck validates the architecture decision records in docs/adr
// against the rules in docs/adr/README.md (ADR-0001).
//
// It is run by TestADRs as part of go test ./...; it has no exported use
// outside this repository.
package adrcheck

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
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

// field describes one frontmatter key. The order of fields is the canonical
// key order: optional keys may be absent, but present keys follow it.
type field struct {
	name     string
	list     bool
	required bool
}

var fields = []field{
	{name: "type", required: true},
	{name: "area", required: true},
	{name: "date", required: true},
	{name: "deciders", required: true},
	{name: "name", required: true},
	{name: "status", required: true},
	{name: "status_note"},
	{name: "tags", list: true, required: true},
	{name: "title", required: true},
	{name: "REFERENCES", list: true},
	{name: "SUPERSEDES", list: true},
}

// edgeKeys are the list keys whose entries point at other ADRs.
var edgeKeys = []string{"REFERENCES", "SUPERSEDES"}

var (
	areas    = []string{"process", "sdk", "v1", "v2beta1"}
	statuses = []string{"accepted", "proposed", "rejected", "superseded"}
	sections = []string{"Context", "Decision", "Alternatives considered", "Consequences"}
)

// laterReferences is the one section allowed after Consequences.
const laterReferences = "Later references"

// scalarRule checks the value of one scalar key when the key is present.
type scalarRule struct {
	key, rule string
	ok        func(a *adr, v string) bool
	msg       func(a *adr, v string) string
}

var scalarRules = []scalarRule{
	{"type", "type",
		func(_ *adr, v string) bool { return v == "adr" },
		func(_ *adr, v string) string { return fmt.Sprintf("type must be 'adr', not %q", v) }},
	{"area", "area",
		func(_ *adr, v string) bool { return slices.Contains(areas, v) },
		func(_ *adr, v string) string {
			return fmt.Sprintf("area %q must be one of %s", v, strings.Join(areas, ", "))
		}},
	{"date", "date",
		func(_ *adr, v string) bool { _, err := time.Parse(time.DateOnly, v); return err == nil },
		func(_ *adr, v string) string { return fmt.Sprintf("date %q must be YYYY-MM-DD", v) }},
	{"deciders", "deciders",
		func(_ *adr, v string) bool { return v != "" },
		func(_ *adr, _ string) string {
			return "deciders must name a role, e.g. 'aura-go-sdk maintainers'"
		}},
	{"name", "name",
		func(a *adr, v string) bool { return v == a.stem },
		func(a *adr, v string) string {
			return fmt.Sprintf("name %q must equal the file name without .md (%q)", v, a.stem)
		}},
	{"status", "status",
		func(_ *adr, v string) bool { return slices.Contains(statuses, v) },
		func(_ *adr, v string) string {
			return fmt.Sprintf("status %q must be one of %s", v, strings.Join(statuses, ", "))
		}},
	{"title", "title",
		func(_ *adr, v string) bool { return v != "" },
		func(_ *adr, _ string) string { return "title must state the decision in one line" }},
}

type adr struct {
	file    string
	number  string
	stem    string
	keys    []string            // frontmatter keys in file order
	scalars map[string]string   // scalar values
	lists   map[string][]string // list values
	lines   []string            // every line of the file
	body    []string            // the lines after the frontmatter
}

// checker holds the directory-wide state shared by every per-file rule.
type checker struct {
	known    map[string]bool // stems of every well-named ADR file, parsed or not
	parsed   map[string]*adr // stems of the ADRs whose frontmatter could be read
	findings []Finding
}

func (c *checker) report(file, rule, format string, args ...any) {
	c.findings = append(c.findings, Finding{File: file, Rule: rule, Msg: fmt.Sprintf(format, args...)})
}

// CheckDir checks every ADR in dir and returns the findings, sorted by file.
// An error is returned only when dir cannot be read.
func CheckDir(dir string) ([]Finding, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	c := &checker{known: map[string]bool{}, parsed: map[string]*adr{}}
	byNumber := map[string][]string{}
	numbers := map[string]string{} // file name to number
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || nonADRFiles[name] {
			continue
		}
		m := fileNameRE.FindStringSubmatch(name)
		if m == nil {
			c.report(name, "file-name", "name the file NNNN-short-kebab-slug.md (four digits, lower-case kebab slug)")
			continue
		}
		// Index every well-named file before parsing, so a file with broken
		// frontmatter still resolves as a link or edge target for the others.
		c.known[strings.TrimSuffix(name, ".md")] = true
		byNumber[m[1]] = append(byNumber[m[1]], name)
		numbers[name] = m[1]
	}

	for num, files := range byNumber {
		if len(files) > 1 {
			slices.Sort(files)
			for _, f := range files {
				c.report(f, "duplicate-number", "number %s is used by %s; the later PR renumbers its ADR to the next free number", num, strings.Join(files, ", "))
			}
		}
	}

	for name, number := range numbers {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		a, err := parse(name, number, string(data))
		if err != nil {
			c.report(name, "frontmatter", "%s", err)
			continue
		}
		c.parsed[a.stem] = a
	}

	for _, a := range c.parsed {
		adrCheck{c, a}.run()
	}

	slices.SortStableFunc(c.findings, func(x, y Finding) int {
		return cmp.Or(cmp.Compare(x.File, y.File), cmp.Compare(x.Rule, y.Rule))
	})
	return c.findings, nil
}

// parse splits the frontmatter from the body. It returns an error when the
// frontmatter cannot be read at all.
func parse(file, number, raw string) (*adr, error) {
	lines := strings.Split(strings.TrimRight(raw, "\n"), "\n")
	if lines[0] != "---" {
		return nil, errors.New("the file must start with a '---' YAML frontmatter block")
	}
	end := slices.Index(lines[1:], "---")
	if end < 0 {
		return nil, errors.New("the frontmatter block is not closed with '---'")
	}
	end++ // index into lines

	a := &adr{
		file:    file,
		number:  number,
		stem:    strings.TrimSuffix(file, ".md"),
		scalars: map[string]string{},
		lists:   map[string][]string{},
		lines:   lines,
		body:    lines[end+1:],
	}
	current := field{}
	for _, l := range lines[1:end] {
		switch {
		case strings.HasPrefix(l, "  - "):
			if !current.list {
				return nil, fmt.Errorf("list item %q is not under a list key (tags, REFERENCES, SUPERSEDES)", l)
			}
			a.lists[current.name] = append(a.lists[current.name], strings.TrimPrefix(l, "  - "))
		case strings.Contains(l, ":"):
			k, v, _ := strings.Cut(l, ":")
			v = strings.TrimSpace(v)
			if slices.Contains(a.keys, k) {
				return nil, fmt.Errorf("key %q appears twice", k)
			}
			a.keys = append(a.keys, k)
			current = lookupField(k) // an unknown key is reported by the key rules
			if current.list {
				if v != "" {
					return nil, fmt.Errorf("%s is a list: put each entry on its own '  - ' line", k)
				}
			} else {
				a.scalars[k] = v
			}
		default:
			return nil, fmt.Errorf("cannot read frontmatter line %q", l)
		}
	}
	return a, nil
}

// lookupField returns the field named k, or a zero field when k is unknown.
func lookupField(k string) field {
	if i := fieldIndex(k); i >= 0 {
		return fields[i]
	}
	return field{name: k}
}

func fieldIndex(k string) int {
	return slices.IndexFunc(fields, func(f field) bool { return f.name == k })
}

func fieldNames() string {
	names := make([]string, len(fields))
	for i, f := range fields {
		names[i] = f.name
	}
	return strings.Join(names, ", ")
}

// adrCheck runs the per-file rules for one parsed ADR.
type adrCheck struct {
	*checker
	a *adr
}

func (x adrCheck) add(rule, format string, args ...any) {
	x.report(x.a.file, rule, format, args...)
}

func (x adrCheck) run() {
	x.checkKeys()
	x.checkScalars()
	x.checkTags()
	edges := x.checkEdges()
	x.checkBody(edges)
	x.checkWholeFile()
}

// checkKeys: every key known, every required key present, canonical order.
func (x adrCheck) checkKeys() {
	pos := -1
	for _, k := range x.a.keys {
		i := fieldIndex(k)
		if i < 0 {
			x.add("frontmatter-key", "unknown key %q; allowed keys are %s", k, fieldNames())
			continue
		}
		if i < pos {
			x.add("frontmatter-order", "key %q is out of order; the order is %s", k, fieldNames())
		}
		pos = max(pos, i)
	}
	for _, f := range fields {
		if f.required && !slices.Contains(x.a.keys, f.name) {
			x.add("frontmatter-missing", "required key %q is missing", f.name)
		}
	}
}

func (x adrCheck) checkScalars() {
	for _, r := range scalarRules {
		if v, ok := x.a.scalars[r.key]; ok && !r.ok(x.a, v) {
			x.add(r.rule, "%s", r.msg(x.a, v))
		}
	}
	// The one cross-field rule.
	if x.a.scalars["status"] == "superseded" && x.a.scalars["status_note"] == "" {
		x.add("status-note", "a superseded ADR needs a status_note naming the ADR that replaced it")
	}
}

// checkTags: present, kebab-case, sorted, unique.
func (x adrCheck) checkTags() {
	if !slices.Contains(x.a.keys, "tags") {
		return // reported by frontmatter-missing
	}
	tags := x.a.lists["tags"]
	if len(tags) == 0 {
		x.add("tags", "give at least one tag")
	}
	for _, t := range tags {
		if !kebabRE.MatchString(t) {
			x.add("tags", "tag %q must be lower-case kebab-case", t)
		}
	}
	if !sortedUnique(tags) {
		x.add("tags", "sort the tags and remove duplicates")
	}
}

// checkEdges checks REFERENCES and SUPERSEDES: not empty when present, each
// entry well-formed and naming an ADR, entries sorted and unique. It returns
// the set of ADR stems the edges name.
func (x adrCheck) checkEdges() map[string]bool {
	edges := map[string]bool{}
	for _, key := range edgeKeys {
		entries := x.a.lists[key]
		if len(entries) == 0 && slices.Contains(x.a.keys, key) {
			x.add("edge-format", "%s is empty: remove the key", key)
		}
		var targets []string
		for _, e := range entries {
			m := edgeRE.FindStringSubmatch(e)
			if m == nil {
				x.add("edge-format", "%s entry %s must be written \"[[adr/NNNN-slug]]\" in double quotes", key, e)
				continue
			}
			targets = append(targets, m[1])
			edges[m[1]] = true
			if !x.known[m[1]] {
				x.add("edge-target", "%s names %s, which is not an ADR in docs/adr", key, m[1])
			}
		}
		if !sortedUnique(targets) {
			x.add("edge-order", "sort the %s entries by number and remove duplicates", key)
		}
	}

	// A superseded ADR must say so. A target whose frontmatter could not be
	// read is skipped here; it carries its own frontmatter finding.
	for _, e := range x.a.lists["SUPERSEDES"] {
		m := edgeRE.FindStringSubmatch(e)
		if m == nil {
			continue
		}
		if t, ok := x.parsed[m[1]]; ok && t.scalars["status"] != "superseded" {
			x.add("supersede-status", "this ADR supersedes %s, so set that ADR's status to superseded with a status_note", m[1])
		}
	}
	return edges
}

// checkBody checks the heading, the sections and the links to other ADRs.
func (x adrCheck) checkBody(edges map[string]bool) {
	var h1s, h2s []string
	inFence := false
	for _, l := range x.a.body {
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
			switch {
			case !x.known[m[1]]:
				x.add("link-target", "the body links to %s, which is not an ADR in docs/adr", m[1])
			case !edges[m[1]]:
				x.add("link-edge", "the body cites %s: add \"[[adr/%s]]\" under REFERENCES (or SUPERSEDES)", m[1], m[1])
			}
		}
	}

	want := fmt.Sprintf("ADR-%s: %s", x.a.number, x.a.scalars["title"])
	if len(h1s) != 1 || h1s[0] != want {
		x.add("heading", "the body needs exactly one level-one heading, '# %s'", want)
	}

	got := h2s
	if n := len(got); n > 0 && got[n-1] == laterReferences {
		got = got[:n-1]
	}
	if !slices.Equal(got, sections) {
		x.add("sections", "the level-two headings must be %s, in that order (plus an optional final '## %s'); found %s",
			quoteAll(sections), laterReferences, quoteAll(h2s))
	}
}

// checkWholeFile applies the rules that scan every line: length and the
// public-record rule.
func (x adrCheck) checkWholeFile() {
	if n := len(x.a.lines); n > MaxLines {
		x.add("length", "the ADR is %d lines; the limit is %d (target 80): cut detail, do not split the decision", n, MaxLines)
	}
	for i, l := range x.a.lines {
		if m := trackerRE.FindString(l); m != "" {
			x.add("public-record", "line %d carries the tracker reference %q; ADRs are public records, describe the problem instead", i+1, m)
		}
	}
}

// sortedUnique reports whether ss is sorted with no repeated entry.
func sortedUnique(ss []string) bool {
	return slices.IsSorted(ss) && len(slices.Compact(slices.Clone(ss))) == len(ss)
}

func quoteAll(ss []string) string {
	q := make([]string, len(ss))
	for i, s := range ss {
		q[i] = "'" + s + "'"
	}
	return "[" + strings.Join(q, ", ") + "]"
}
