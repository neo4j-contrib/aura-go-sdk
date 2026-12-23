package v2beta1

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// resourcePathLiteral matches a string that starts like a v2beta1 resource path.
var resourcePathLiteral = regexp.MustCompile(`^/?(organizations|projects|instances|databases|backups|users|invites)/`)

// findHandBuiltPaths reports request paths built outside the internal/utils
// path helpers (ADR-0003, decision 5):
//   - a utils.*Path(...) result with a suffix concatenated onto it
//   - fmt.Sprintf with a format that starts with a resource segment or "%s/"
//   - a string literal that starts with a resource segment and a slash
func findHandBuiltPaths(fset *token.FileSet, f *ast.File) []string {
	var found []string
	report := func(n ast.Node, what string) {
		found = append(found, fset.Position(n.Pos()).String()+": "+what)
	}
	isPathHelperCall := func(e ast.Expr) bool {
		call, ok := e.(*ast.CallExpr)
		if !ok {
			return false
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return false
		}
		pkg, ok := sel.X.(*ast.Ident)
		return ok && pkg.Name == "utils" && strings.HasSuffix(sel.Sel.Name, "Path")
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.BinaryExpr:
			if n.Op == token.ADD && (isPathHelperCall(n.X) || isPathHelperCall(n.Y)) {
				report(n, "a suffix is concatenated onto a utils path helper")
			}
		case *ast.CallExpr:
			sel, ok := n.Fun.(*ast.SelectorExpr)
			if !ok || len(n.Args) == 0 {
				return true
			}
			if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "fmt" && sel.Sel.Name == "Sprintf" {
				if lit, ok := n.Args[0].(*ast.BasicLit); ok && lit.Kind == token.STRING {
					format, err := strconv.Unquote(lit.Value)
					if err == nil && (resourcePathLiteral.MatchString(format) || strings.HasPrefix(format, "%s/")) {
						report(n, "a path is formatted with fmt.Sprintf")
						return false // do not report the format literal again
					}
				}
			}
		case *ast.BasicLit:
			if n.Kind != token.STRING {
				return true
			}
			if s, err := strconv.Unquote(n.Value); err == nil && resourcePathLiteral.MatchString(s) {
				report(n, "a string literal holds a resource path")
			}
		}
		return true
	})
	return found
}

// TestNoHandBuiltPaths fails when a v2beta1 service builds a request path
// itself instead of calling a helper in internal/utils/path_helpers.go.
func TestNoHandBuiltPaths(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	var found []string
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		f, err := parser.ParseFile(fset, name, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		found = append(found, findHandBuiltPaths(fset, f)...)
	}
	for _, f := range found {
		t.Error(f)
	}
	if len(found) > 0 {
		t.Log("Rule: v2beta1 request paths come from internal/utils/path_helpers.go (ADR-0003).\n" +
			"Fix: add a helper there (e.g. InstanceResumePath) and call it.\n" +
			"Escalate: if a path cannot be expressed as a helper, raise it with the maintainers; do not exempt it here (ADR-0010).")
	}
}

func TestFindHandBuiltPaths_Detects(t *testing.T) {
	const src = `package x

func f(org, proj, inst string) {
	_ = utils.SingleInstancePath(org, proj, inst) + "/pause"
	_ = "/pause" + utils.SingleInstancePath(org, proj, inst)
	_ = fmt.Sprintf("organizations/%s", org)
	_ = fmt.Sprintf("%s/pause", inst)
	_ = "organizations/" + org
	_ = utils.SingleInstancePath(org, proj, inst)
	_ = fmt.Sprintf("instance %s paused", inst)
	_ = "aura-go-sdk/v2beta1/" + version
	_ = "organization ID"
}
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "x.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	found := findHandBuiltPaths(fset, f)
	wantLines := []string{"x.go:4:", "x.go:5:", "x.go:6:", "x.go:7:", "x.go:8:"}
	if len(found) != len(wantLines) {
		t.Fatalf("found %d hand-built paths, want %d: %v", len(found), len(wantLines), found)
	}
	for i, want := range wantLines {
		if !strings.HasPrefix(found[i], want) {
			t.Errorf("finding %d = %q, want it on %s", i, found[i], want)
		}
	}
}
