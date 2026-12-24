package v2beta1

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// requestMethods are the api.RequestService methods whose second argument is
// the request target.
var requestMethods = map[string]bool{"Get": true, "Post": true, "Patch": true, "Put": true, "Delete": true}

// findHandBuiltPaths reports every <x>.api.<Method>(ctx, target, …) call whose
// target is not built by a helper in internal/utils/path_helpers.go
// (ADR-0003, decision 5). The target must be a direct utils.*Path(...) call,
// or a local variable whose every assignment in the enclosing function is one.
// Checking where the target is used, rather than hunting for concatenations,
// leaves no shape to slip through: a literal, a Sprintf, a suffix or a query
// added through a second variable all fail the same rule.
func findHandBuiltPaths(fset *token.FileSet, f *ast.File) []string {
	var found []string
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		helperVars := pathHelperVars(fn.Body)
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || !isRequestCall(call) {
				return true
			}
			if len(call.Args) >= 2 {
				arg := call.Args[1]
				if isPathHelperCall(arg) {
					return true
				}
				if id, ok := arg.(*ast.Ident); ok && helperVars[id.Name] {
					return true
				}
			}
			found = append(found, fset.Position(call.Pos()).String()+": the request target is not built by a utils path helper")
			return true
		})
	}
	return found
}

// isRequestCall reports whether call is <x>.api.<Method>(…) for a request method.
func isRequestCall(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || !requestMethods[sel.Sel.Name] {
		return false
	}
	recv, ok := sel.X.(*ast.SelectorExpr)
	return ok && recv.Sel.Name == "api"
}

// isPathHelperCall reports whether e is a direct utils.<Name>Path(…) call.
func isPathHelperCall(e ast.Expr) bool {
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

// pathHelperVars returns the names of the local variables in body that are
// assigned at least once and only ever from a path helper call. Any other
// assignment — a literal, a concatenation, +=, a declaration without a value —
// disqualifies the name for the whole function.
func pathHelperVars(body *ast.BlockStmt) map[string]bool {
	ok := map[string]bool{}
	bad := map[string]bool{}
	record := func(name string, rhs ast.Expr) {
		if rhs != nil && isPathHelperCall(rhs) {
			ok[name] = true
		} else {
			bad[name] = true
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			plain := n.Tok == token.DEFINE || n.Tok == token.ASSIGN
			for i, lhs := range n.Lhs {
				id, isIdent := lhs.(*ast.Ident)
				if !isIdent {
					continue
				}
				var rhs ast.Expr
				if plain && len(n.Rhs) == len(n.Lhs) {
					rhs = n.Rhs[i]
				}
				record(id.Name, rhs)
			}
		case *ast.ValueSpec:
			for i, id := range n.Names {
				var rhs ast.Expr
				if len(n.Values) == len(n.Names) {
					rhs = n.Values[i]
				}
				record(id.Name, rhs)
			}
		}
		return true
	})
	for name := range bad {
		delete(ok, name)
	}
	return ok
}

// TestNoHandBuiltPaths fails when a v2beta1 service sends a request whose
// target was not built by a helper in internal/utils/path_helpers.go.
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
		t.Log("Rule: v2beta1 request targets, query strings included, come from internal/utils/path_helpers.go (ADR-0003).\n" +
			"Fix: add a helper there (e.g. InstanceResumePath, or one taking the query values) and pass its result to the request call.\n" +
			"Escalate: if a target cannot be expressed as a helper, raise it with the maintainers; do not exempt it here (ADR-0010).")
	}
}

func TestFindHandBuiltPaths_Detects(t *testing.T) {
	const src = `package x

func ok(s *svc, org, proj, inst string) {
	s.api.Get(ctx, utils.SingleInstancePath(org, proj, inst))
	path := utils.InstanceResumePath(org, proj, inst)
	s.api.Post(ctx, path, "")
	s.api.Delete(ctx, path)
	s.logger.Get(ctx, "organizations") // not a request call
}

func bad(s *svc, org, proj, inst string) {
	s.api.Get(ctx, "organizations")
	s.api.Get(ctx, utils.SingleInstancePath(org, proj, inst)+"/pause")
	s.api.Get(ctx, fmt.Sprintf("organizations/%s", org))
	base := utils.SingleInstancePath(org, proj, inst)
	full := base + "?q=1"
	s.api.Get(ctx, full)
	grown := utils.SingleInstancePath(org, proj, inst)
	grown += "/pause"
	s.api.Patch(ctx, grown, "")
	var later string
	later = utils.SingleOrgPath(org)
	s.api.Get(ctx, later)
	s.api.Get(ctx)
}
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "x.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	found := findHandBuiltPaths(fset, f)
	wantLines := []string{"x.go:12:", "x.go:13:", "x.go:14:", "x.go:17:", "x.go:20:", "x.go:23:", "x.go:24:"}
	if len(found) != len(wantLines) {
		t.Fatalf("found %d hand-built targets, want %d: %v", len(found), len(wantLines), found)
	}
	for i, want := range wantLines {
		if !strings.HasPrefix(found[i], want) {
			t.Errorf("finding %d = %q, want it on %s", i, found[i], want)
		}
	}
}
