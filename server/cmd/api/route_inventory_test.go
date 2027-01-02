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

	"eventin/internal/lib/permission"
)

// signedInOnly lists the routes that need only a signed-in user, each with
// where its access is actually scoped. Anything else behind m.Authorization
// must use m.RequirePermission or call authorizeEvent in its handler.
var signedInOnly = map[string]string{
	"GET /api/v1/me":                               "the caller's own profile",
	"GET /api/v1/me/tickets":                       "the caller's own tickets",
	"POST /api/v1/me/tickets/:slug/replace":        "the caller's own tickets",
	"POST /api/v1/me/tickets/:slug/transfer":       "the caller's own tickets (MemberRegistrationID by verified email)",
	"GET /api/v1/me/tickets/:slug/totp":            "the caller's own tickets",
	"GET /api/v1/me/series":                        "the caller's own series",
	"GET /api/v1/me/series/:id/people/:person_ref": "the caller's own series",
	"POST /api/v1/me/series/:id/people/:person_ref/materials/:material_id/open":     "the caller's own series",
	"GET /api/v1/me/series/:id/people/:person_ref/certificates/:certificate_id/pdf": "the caller's own series",
	"POST /api/v1/me/delete-account":                                                "the caller's own account",
	"GET /api/v1/manage/events":                                                     "the repository keeps events the caller staffs unless global events.view",
	"GET /api/v1/attendees":                                                         "requireDirectoryAccess: managers or global attendees.view",
	"GET /api/v1/attendees/history":                                                 "requireDirectoryAccess: managers or global attendees.view",
	"GET /api/v1/email-jobs/history":                                                "managers or global reports.view; per-event filter uses authorizeEventIn",
	"GET /api/v1/events/:id/checkins/search":                                        "event_staff or global check-in (globalCheckinRole)",
	"POST /api/v1/events/:id/checkins":                                              "loadStaffAccessTx: event_staff or global check-in role",
	"POST /api/v1/events/:id/checkins/checkout":                                     "loadStaffAccessTx: event_staff or global check-in role",
	"POST /api/v1/events/:id/consumption/redeem":                                    "loadStaffAccessTx: event_staff or global check-in role",
}

// apiKeyRoutes lists every route that accepts X-API-Key via
// AuthorizationOrKey, mapped to its canonical sorted comma-separated scope list
// ("" when any valid key is accepted). PR 0.2 ships none; PR 0.5 adds the
// first read routes.
var apiKeyRoutes = map[string]string{}

var (
	eventGuards     = map[string]bool{"authorizeEvent": true, "authorizeEventID": true, "authorizeEventIn": true}
	routeHTTPMethod = map[string]bool{"Get": true, "Post": true, "Put": true, "Patch": true, "Delete": true, "All": true}
	scopeConstValue = map[string]string{"permission.EventsView": permission.EventsView}
)

type routeGroup struct {
	prefix         string
	authenticated  bool
	acceptsAPIKey  bool
	apiKeyScopes   string
	permissionized bool
}

type route struct {
	method, path string
	routeGroup
	handler string // EventHandler method name, "" for other handlers
}

type parsedFileResult struct {
	routes   []route
	unmapped []string
}

func TestEveryPrivateRouteChecksAPermission(t *testing.T) {
	guarded := eventHandlersCallingGuards(t)
	routes := declaredRoutes(t, nonTestGoFiles(t)...)
	if len(routes) < 100 {
		t.Fatalf("found only %d routes; the parser no longer matches routes.go", len(routes))
	}

	seen := map[string]bool{}
	for _, r := range routes {
		key := r.method + " " + r.path
		seen[key] = true
		if !r.authenticated || r.permissionized || guarded[r.handler] {
			continue
		}
		if _, ok := signedInOnly[key]; !ok {
			t.Errorf("%s is signed-in only: add m.RequirePermission, call authorizeEvent in its handler, or list it in signedInOnly with a reason", key)
		}
	}
	for key := range signedInOnly {
		if !seen[key] {
			t.Errorf("signedInOnly lists %s, which no longer exists", key)
		}
	}
}

func TestEveryAPIKeyRouteIsListed(t *testing.T) {
	files := parseGoFiles(t, nonTestGoFiles(t)...)
	for _, problem := range checkAPIKeyFiles(files, apiKeyRoutes) {
		t.Error(problem)
	}
}

func TestAPIKeyInventoryRejectsUnlistedRoute(t *testing.T) {
	const (
		routeSrc = `package main
func register(v1 any, m any, h any) {
	v1.Get("/secret", m.AuthorizationOrKey(permission.EventsView), h.Secret)
	var ka = m.AuthorizationOrKey()
	v1.Get("/alias", ka, h.Alias)
	v1.Get("/session-only", m.Authorization, h.Session)
}`
		otherFileSrc = `package main
func registerExtra(v1 any, m any, h any) {
	v1.All("/zz-all", m.AuthorizationOrKey(), h.All)
	v1.Use("/zz-use", m.AuthorizationOrKey())
	v1.Get("/zz-use/item", h.Item)
}`
	)
	fset := token.NewFileSet()
	f1, err := parser.ParseFile(fset, "synthetic_routes.go", routeSrc, 0)
	if err != nil {
		t.Fatal(err)
	}
	f2, err := parser.ParseFile(fset, "synthetic_extra.go", otherFileSrc, 0)
	if err != nil {
		t.Fatal(err)
	}

	problems := checkAPIKeyFiles([]*ast.File{f1, f2}, map[string]string{
		"GET /api/v1/session-only": "events.view",
		"GET /api/v1/secret":       "attendees.view",
	})
	mustContain := []string{
		"GET /api/v1/secret scope mismatch",
		"GET /api/v1/alias accepts X-API-Key",
		"ALL /api/v1/zz-all accepts X-API-Key",
		"unmapped AuthorizationOrKey",
		"apiKeyRoutes lists GET /api/v1/session-only",
	}
	joined := strings.Join(problems, "\n")
	for _, want := range mustContain {
		if !strings.Contains(joined, want) {
			t.Errorf("missing expected problem %q in:\n%s", want, joined)
		}
	}

	ok := checkAPIKeyFiles([]*ast.File{f1}, map[string]string{
		"GET /api/v1/secret": "events.view",
		"GET /api/v1/alias":  "",
	})
	if len(ok) != 0 {
		t.Fatalf("unexpected problems for matching list: %v", ok)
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

func checkAPIKeyFiles(files []*ast.File, allow map[string]string) []string {
	var problems []string
	keyed := map[string]bool{}
	for _, f := range files {
		res := parseFileRoutes(f)
		problems = append(problems, res.unmapped...)
		for _, r := range res.routes {
			if !r.acceptsAPIKey {
				continue
			}
			key := r.method + " " + r.path
			keyed[key] = true
			problems = appendKeyRouteProblem(problems, allow, key, r.apiKeyScopes)
		}
	}
	for key := range allow {
		if !keyed[key] {
			problems = append(problems, "apiKeyRoutes lists "+key+", which does not use m.AuthorizationOrKey")
		}
	}
	return problems
}

func appendKeyRouteProblem(problems []string, allow map[string]string, key, scopes string) []string {
	want, ok := allow[key]
	if !ok {
		return append(problems, key+" accepts X-API-Key but is not listed in apiKeyRoutes")
	}
	if want != scopes {
		return append(problems, key+" scope mismatch: middleware has "+quoteOrAny(scopes)+", apiKeyRoutes has "+quoteOrAny(want))
	}
	return problems
}

func quoteOrAny(s string) string {
	if s == "" {
		return `""`
	}
	return `"` + s + `"`
}

func declaredRoutes(t *testing.T, files ...string) []route {
	t.Helper()
	var routes []route
	for _, f := range parseGoFiles(t, files...) {
		routes = append(routes, parseFileRoutes(f).routes...)
	}
	return routes
}

func parseFileRoutes(f *ast.File) parsedFileResult {
	groups := map[string]routeGroup{"r": {}, "v1": {prefix: "/api/v1"}}
	guards := map[string]bool{}
	keyAuthVars := map[string]string{}
	varCalls := map[string]*ast.CallExpr{}
	mappedCalls := map[*ast.CallExpr]bool{}
	var routes []route
	var unmapped []string

	ast.Inspect(f, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.AssignStmt:
			recordGuard(guards, keyAuthVars, varCalls, node)
			recordGroup(groups, guards, keyAuthVars, varCalls, mappedCalls, node)
		case *ast.ValueSpec:
			recordValueGuard(guards, keyAuthVars, varCalls, node)
		case *ast.CallExpr:
			r, ok := routeFromCall(groups, guards, keyAuthVars, varCalls, mappedCalls, node)
			if ok {
				routes = append(routes, r)
				return true
			}
			if isUseWithAPIKey(node, keyAuthVars) {
				unmapped = append(unmapped, "unmapped AuthorizationOrKey passed to Use")
			}
		}
		return true
	})

	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if ok && isAPIKeyAuthCall(call) && !mappedCalls[call] {
			unmapped = append(unmapped, "unmapped AuthorizationOrKey call")
		}
		return true
	})
	return parsedFileResult{routes: routes, unmapped: unmapped}
}

func recordGuard(guards map[string]bool, keyAuthVars map[string]string, varCalls map[string]*ast.CallExpr, assign *ast.AssignStmt) {
	if len(assign.Rhs) != 1 {
		return
	}
	ident, ok := assign.Lhs[0].(*ast.Ident)
	if !ok {
		return
	}
	recordGuardExpr(ident.Name, assign.Rhs[0], guards, keyAuthVars, varCalls)
}

func recordValueGuard(guards map[string]bool, keyAuthVars map[string]string, varCalls map[string]*ast.CallExpr, spec *ast.ValueSpec) {
	if len(spec.Names) != 1 || len(spec.Values) != 1 {
		return
	}
	recordGuardExpr(spec.Names[0].Name, spec.Values[0], guards, keyAuthVars, varCalls)
}

func recordGuardExpr(name string, rhs ast.Expr, guards map[string]bool, keyAuthVars map[string]string, varCalls map[string]*ast.CallExpr) {
	if isPermissionCall(rhs) {
		guards[name] = true
	}
	call, ok := rhs.(*ast.CallExpr)
	if !ok || !isAPIKeyAuthCall(call) {
		return
	}
	keyAuthVars[name] = canonicalScopes(call.Args)
	varCalls[name] = call
}

func isPermissionCall(e ast.Expr) bool {
	return strings.HasPrefix(exprString(e), "m.RequirePermission(")
}

func isAPIKeyAuthCall(e ast.Expr) bool {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "AuthorizationOrKey"
}

func isUseWithAPIKey(call *ast.CallExpr, keyAuthVars map[string]string) bool {
	_, method, ok := receiverCall(call)
	if !ok || method != "Use" {
		return false
	}
	for _, arg := range call.Args {
		if _, isVar := keyAuthVars[exprString(arg)]; isVar || isAPIKeyAuthCall(arg) {
			return true
		}
	}
	return false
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

func recordGroup(groups map[string]routeGroup, guards map[string]bool, keyAuthVars map[string]string,
	varCalls map[string]*ast.CallExpr, mappedCalls map[*ast.CallExpr]bool, assign *ast.AssignStmt) {
	if len(assign.Rhs) != 1 {
		return
	}
	ident, ok := assign.Lhs[0].(*ast.Ident)
	if !ok {
		return
	}
	call, ok := assign.Rhs[0].(*ast.CallExpr)
	if !ok {
		return
	}
	base, method, ok := receiverCall(call)
	parent, known := groups[base]
	if !ok || !known || method != "Group" {
		return
	}
	g := withMiddleware(parent, guards, keyAuthVars, varCalls, mappedCalls, call.Args[1:])
	g.prefix = parent.prefix + stringArg(call.Args[0])
	groups[ident.Name] = g
}

func routeFromCall(groups map[string]routeGroup, guards map[string]bool, keyAuthVars map[string]string,
	varCalls map[string]*ast.CallExpr, mappedCalls map[*ast.CallExpr]bool, call *ast.CallExpr) (route, bool) {
	base, method, ok := receiverCall(call)
	parent, known := groups[base]
	if !ok || !known || !routeHTTPMethod[method] || len(call.Args) < 2 {
		return route{}, false
	}
	path := strings.TrimSuffix(parent.prefix+stringArg(call.Args[0]), "/")
	r := route{method: strings.ToUpper(method), path: path, routeGroup: withMiddleware(parent, guards, keyAuthVars, varCalls, mappedCalls, call.Args[1:])}
	if sel, ok := call.Args[len(call.Args)-1].(*ast.SelectorExpr); ok && exprString(sel.X) == "h.Event" {
		r.handler = sel.Sel.Name
	}
	return r, true
}

func withMiddleware(g routeGroup, guards map[string]bool, keyAuthVars map[string]string,
	varCalls map[string]*ast.CallExpr, mappedCalls map[*ast.CallExpr]bool, args []ast.Expr) routeGroup {
	for _, arg := range args {
		s := exprString(arg)
		g.permissionized = g.permissionized || isPermissionCall(arg) || guards[s]
		g.authenticated = g.authenticated || s == "m.Authorization"
		if call, ok := arg.(*ast.CallExpr); ok && isAPIKeyAuthCall(call) {
			g.acceptsAPIKey = true
			g.authenticated = true
			g.apiKeyScopes = canonicalScopes(call.Args)
			mappedCalls[call] = true
			continue
		}
		if scopes, ok := keyAuthVars[s]; ok {
			g.acceptsAPIKey = true
			g.authenticated = true
			g.apiKeyScopes = scopes
			mappedCalls[varCalls[s]] = true
		}
	}
	return g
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
