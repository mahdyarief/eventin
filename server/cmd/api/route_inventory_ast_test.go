package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func isPermissionCall(e ast.Expr) bool {
	s := exprString(e)
	return strings.HasPrefix(s, "m.RequirePermission(") ||
		strings.HasPrefix(s, "m.RequireAnyPermission(")
}

func isAPIKeySelector(sel *ast.SelectorExpr) bool {
	return apiKeyAuthMethod[sel.Sel.Name]
}

func apiKeyCallLabel(call *ast.CallExpr) string {
	if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
		return sel.Sel.Name
	}
	return "AuthorizationOrKey"
}

func opaqueCalleeLabel(fun ast.Expr) string {
	if _, ok := fun.(*ast.FuncLit); ok {
		return "anonymous function"
	}
	if s := exprString(fun); s != "" {
		return s
	}
	return "expression"
}

func exprMentionsAPIKeyAuth(e ast.Expr) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok && isAPIKeySelector(sel) {
			found = true
			return false
		}
		return !found
	})
	return found
}

func valueSpecName(vs *ast.ValueSpec) string {
	if len(vs.Names) == 0 {
		return "<anonymous>"
	}
	return vs.Names[0].Name
}

func callIdentName(fun ast.Expr) (string, bool) {
	ident, ok := fun.(*ast.Ident)
	return identName(ident), ok
}

func identName(ident *ast.Ident) string {
	if ident == nil {
		return ""
	}
	return ident.Name
}

func paramNameAt(fn *ast.FuncDecl, idx int) string {
	if fn.Type.Params == nil {
		return ""
	}
	pos := 0
	for _, field := range fn.Type.Params.List {
		count := len(field.Names)
		if count == 0 {
			pos++
			continue
		}
		if idx < pos+count {
			return field.Names[idx-pos].Name
		}
		pos += count
	}
	return ""
}

func canonicalScopes(args []ast.Expr) string {
	scopes := make([]string, 0, len(args))
	for _, arg := range args {
		raw := exprString(arg)
		if mapped, ok := scopeConstValue[raw]; ok {
			scopes = append(scopes, mapped)
			continue
		}
		if s := stringArg(arg); s != "" {
			scopes = append(scopes, s)
			continue
		}
		scopes = append(scopes, raw)
	}
	slices.Sort(scopes)
	return strings.Join(scopes, ",")
}

func receiverCall(call *ast.CallExpr) (string, string, bool) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", "", false
	}
	ident, ok := sel.X.(*ast.Ident)
	if !ok {
		return "", "", false
	}
	return ident.Name, sel.Sel.Name, true
}

func stringArg(e ast.Expr) string {
	lit, ok := e.(*ast.BasicLit)
	if !ok {
		return ""
	}
	return strings.Trim(lit.Value, `"`)
}

func exprString(e ast.Expr) string {
	switch v := e.(type) {
	case *ast.Ident:
		return v.Name
	case *ast.SelectorExpr:
		return exprString(v.X) + "." + v.Sel.Name
	case *ast.CallExpr:
		return exprString(v.Fun) + "("
	default:
		return ""
	}
}

func nonTestGoFiles(t *testing.T) []string {
	t.Helper()
	matches, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, name := range matches {
		if !strings.HasSuffix(name, "_test.go") {
			out = append(out, name)
		}
	}
	return out
}

func parseGoFiles(t *testing.T, files ...string) []*ast.File {
	t.Helper()
	fset := token.NewFileSet()
	out := make([]*ast.File, 0, len(files))
	for _, file := range files {
		f, err := parser.ParseFile(fset, file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, f)
	}
	return out
}

var unmappedRouteMethods = map[string]bool{
	"Add": true, "Use": true, "Head": true, "Options": true,
	"Route": true, "Static": true, "Mount": true, "Trace": true,
	"Connect": true, "Query": true, "RouteChain": true, "Domain": true,
}

// chainedGroupCall names a call chained onto a known group's own call, such as
// v1.Group("/x").Add(...), whose routes the parser cannot see.
func (sc *parseScope) chainedGroupCall(call *ast.CallExpr) (string, bool) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	inner, ok := sel.X.(*ast.CallExpr)
	if !ok {
		return "", false
	}
	base, method, ok := receiverCall(inner)
	if _, known := sc.groups[base]; !ok || !known {
		return "", false
	}
	return base + "." + method + "()." + sel.Sel.Name, true
}

func (sc *parseScope) isUnrecognizedGroupMethod(call *ast.CallExpr, callFunArg map[*ast.CallExpr]bool, out *parsedFileResult) bool {
	base, method, ok := receiverCall(call)
	if !ok || !unmappedRouteMethods[method] {
		return false
	}
	if _, known := sc.groups[base]; !known {
		return false
	}
	if callFunArg[call] {
		return false
	}
	// Authula mounts its handler directly under authBasePath on the root app.
	if base == "r" && method == "Use" && len(call.Args) >= 1 && exprString(call.Args[0]) == "authBasePath" {
		return false
	}
	out.unmapped = append(out.unmapped, "unmapped route registration method "+base+"."+method)
	return true
}

func declaredRoutes(t *testing.T, files ...string) []route {
	t.Helper()
	return parseAllFiles(parseGoFiles(t, files...)).routes
}

func eventHandlersCallingGuards(t *testing.T) map[string]bool {
	t.Helper()
	dir := filepath.Join("..", "..", "internal", "handlers")
	pkgs, err := parser.ParseDir(token.NewFileSet(), dir, func(fi fs.FileInfo) bool {
		return !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0)
	if err != nil {
		t.Fatal(err)
	}
	guarded := map[string]bool{}
	for _, pkg := range pkgs {
		for _, f := range pkg.Files {
			for _, decl := range f.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if ok && isEventHandlerMethod(fn) && callsGuard(fn.Body) {
					guarded[fn.Name.Name] = true
				}
			}
		}
	}
	return guarded
}

func isEventHandlerMethod(fn *ast.FuncDecl) bool {
	if fn.Recv == nil || len(fn.Recv.List) != 1 {
		return false
	}
	star, ok := fn.Recv.List[0].Type.(*ast.StarExpr)
	return ok && exprString(star.X) == "EventHandler"
}

func callsGuard(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return !found
		}
		name := exprString(call.Fun)
		found = found || eventGuards[name[strings.LastIndex(name, ".")+1:]]
		return !found
	})
	return found
}
