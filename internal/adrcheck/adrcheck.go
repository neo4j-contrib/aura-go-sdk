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
	"io/fs"
	"os"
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
	required bool
	list     *listRule   // non-nil for a list key
	scalar   *scalarRule // the value rule of a scalar key, if it has one
}

// listRule is the rule shared by every list key: not empty when present,
// each entry checked, entries sorted and unique.
type listRule struct {
	emptyRule string
	emptyMsg  func(key string) string
	orderRule string
	orderMsg  func(key string) string
	// entry checks one entry and returns the value it sorts by; keep is
	// false when the entry is too malformed to take part in the order rule.
	entry func(x adrCheck, key, e string) (value string, keep bool)
	edge  bool // entries name other ADRs
}

var tagList = &listRule{
	emptyRule: "tags", emptyMsg: func(string) string { return "give at least one tag" },
	orderRule: "tags", orderMsg: func(string) string { return "sort the tags and remove duplicates" },
	entry: func(x adrCheck, _, t string) (string, bool) {
		if !kebabRE.MatchString(t) {
			x.add("tags", "tag %q must be lower-case kebab-case", t)
		}
		return t, true
	},
}

var edgeList = &listRule{
	emptyRule: "edge-format", emptyMsg: func(key string) string { return key + " is empty: remove the key" },
	orderRule: "edge-order", orderMsg: func(key string) string {
		return "sort the " + key + " entries by number and remove duplicates"
	},
	entry: func(x adrCheck, key, e string) (string, bool) {
		m := edgeRE.FindStringSubmatch(e)
		if m == nil {
			x.add("edge-format", "%s entry %s must be written \"[[adr/NNNN-slug]]\" in double quotes", key, e)
			return "", false
		}
		if !x.known[m[1]] {
			x.add("edge-target", "%s names %s, which is not an ADR in docs/adr", key, m[1])
		}
		return m[1], true
	},
	edge: true,
}

var fields = []field{
	{name: "type", required: true, scalar: &scalarRule{
		func(_ *adr, v string) bool { return v == "adr" },
		func(_ *adr, v string) string { return fmt.Sprintf("type must be 'adr', not %q", v) }}},
	{name: "area", required: true, scalar: &scalarRule{
		func(_ *adr, v string) bool { return slices.Contains(areas, v) },
		func(_ *adr, v string) string {
			return fmt.Sprintf("area %q must be one of %s", v, strings.Join(areas, ", "))
		}}},
	{name: "date", required: true, scalar: &scalarRule{
		func(_ *adr, v string) bool { _, err := time.Parse(time.DateOnly, v); return err == nil },
		func(_ *adr, v string) string { return fmt.Sprintf("date %q must be YYYY-MM-DD", v) }}},
	{name: "deciders", required: true, scalar: &scalarRule{
		func(_ *adr, v string) bool { return v != "" },
		func(_ *adr, _ string) string {
			return "deciders must name a role, e.g. 'aura-go-sdk maintainers'"
		}}},
	{name: "name", required: true, scalar: &scalarRule{
		func(a *adr, v string) bool { return v == a.stem },
		func(a *adr, v string) string {
			return fmt.Sprintf("name %q must equal the file name without .md (%q)", v, a.stem)
		}}},
	{name: "status", required: true, scalar: &scalarRule{
		func(_ *adr, v string) bool { return slices.Contains(statuses, v) },
		func(_ *adr, v string) string {
			return fmt.Sprintf("status %q must be one of %s", v, strings.Join(statuses, ", "))
		}}},
	{name: "status_note"},
	{name: "tags", required: true, list: tagList},
	{name: "title", required: true, scalar: &scalarRule{
		func(_ *adr, v string) bool { return v != "" },
		func(_ *adr, _ string) string { return "title must state the decision in one line" }}},
	{name: "REFERENCES", list: edgeList},
	{name: "SUPERSEDES", list: edgeList},
}

var (
	areas    = []string{"process", "sdk", "v1", "v2beta1"}
	statuses = []string{"accepted", "proposed", "rejected", "superseded"}
	sections = []string{"Context", "Decision", "Alternatives considered", "Consequences"}
)

// laterReferences is the one section allowed after Consequences.
const laterReferences = "Later references"

// scalarRule checks the value of a scalar key when the key is present. The
// key's name is the rule id of its findings.
type scalarRule struct {
	ok  func(a *adr, v string) bool
	msg func(a *adr, v string) string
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
	// Reading through an fs.FS confines every read to dir: each name below is
	// a single path element taken from listing that directory.
	adrFS := os.DirFS(dir)
	entries, err := fs.ReadDir(adrFS, ".")
	if err != nil {
		return nil, err
	}

	c := &checker{known: map[string]bool{}, parsed: map[string]*adr{}}
	byNumber := map[string][]string{}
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
		// Every well-named file is known, even when its frontmatter cannot be
		// read, so it still resolves as a link or edge target for the others.
		// The cross-file rules run only after this loop has seen every file.
		c.known[strings.TrimSuffix(name, ".md")] = true
		byNumber[m[1]] = append(byNumber[m[1]], name)

		data, err := fs.ReadFile(adrFS, name)
		if err != nil {
			return nil, err
		}
		a, err := parse(name, m[1], string(data))
		if err != nil {
			c.report(name, "frontmatter", "%s", err)
			continue
		}
		c.parsed[a.stem] = a
	}

	for num, files := range byNumber {
		if len(files) > 1 {
			slices.Sort(files)
			for _, f := range files {
				c.report(f, "duplicate-number", "number %s is used by %s; the later PR renumbers its ADR to the next free number", num, strings.Join(files, ", "))
			}
		}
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
	listKey := "" // the list key that '  - ' items belong to, if any
	for _, l := range lines[1:end] {
		switch {
		case strings.HasPrefix(l, "  - "):
			if listKey == "" {
				return nil, fmt.Errorf("list item %q is not under a list key (tags, REFERENCES, SUPERSEDES)", l)
			}
			a.lists[listKey] = append(a.lists[listKey], strings.TrimPrefix(l, "  - "))
		case strings.Contains(l, ":"):
			k, v, _ := strings.Cut(l, ":")
			v = strings.TrimSpace(v)
			if slices.Contains(a.keys, k) {
				return nil, fmt.Errorf("key %q appears twice", k)
			}
			a.keys = append(a.keys, k)
			// An unknown key is kept as a scalar; checkKeys reports it.
			listKey = ""
			if f, known := lookupField(k); known && f.list != nil {
				if v != "" {
					return nil, fmt.Errorf("%s is a list: put each entry on its own '  - ' line", k)
				}
				listKey = k
				continue
			}
			a.scalars[k] = v
		default:
			return nil, fmt.Errorf("cannot read frontmatter line %q", l)
		}
	}
	return a, nil
}

// lookupField returns the field named k, and false when k is unknown.
func lookupField(k string) (field, bool) {
	if i := fieldIndex(k); i >= 0 {
		return fields[i], true
	}
	return field{}, false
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
	edges := x.checkLists()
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
	for _, f := range fields {
		if r := f.scalar; r != nil {
			if v, ok := x.a.scalars[f.name]; ok && !r.ok(x.a, v) {
				x.add(f.name, "%s", r.msg(x.a, v))
			}
		}
	}
	// The one cross-field rule.
	if x.a.scalars["status"] == "superseded" && x.a.scalars["status_note"] == "" {
		x.add("status-note", "a superseded ADR needs a status_note naming the ADR that replaced it")
	}
}

// checkLists applies each list key's rule and the supersede-status rule.
// It returns the set of ADR stems the edge keys name.
func (x adrCheck) checkLists() map[string]bool {
	edges := map[string]bool{}
	var supersedes []string
	for _, f := range fields {
		r := f.list
		if r == nil || !slices.Contains(x.a.keys, f.name) {
			continue // absence is reported by frontmatter-missing when required
		}
		entries := x.a.lists[f.name]
		if len(entries) == 0 {
			x.add(r.emptyRule, "%s", r.emptyMsg(f.name))
		}
		var values []string // the entries well-formed enough to sort
		for _, e := range entries {
			v, keep := r.entry(x, f.name, e)
			if !keep {
				continue
			}
			values = append(values, v)
			if r.edge {
				edges[v] = true
			}
		}
		if !sortedUnique(values) {
			x.add(r.orderRule, "%s", r.orderMsg(f.name))
		}
		if f.name == "SUPERSEDES" {
			supersedes = values
		}
	}

	// A superseded ADR must say so. A target whose frontmatter could not be
	// read has its own frontmatter finding, so it is skipped here.
	for _, v := range supersedes {
		if t, ok := x.parsed[v]; ok && t.scalars["status"] != "superseded" {
			x.add("supersede-status", "this ADR supersedes %s, so set that ADR's status to superseded with a status_note", v)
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
