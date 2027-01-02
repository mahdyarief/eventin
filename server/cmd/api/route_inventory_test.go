package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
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
// m.AuthorizationOrKey, with its scope requirement. PR 0.2 ships none; PR 0.3
// adds the first read routes.
var apiKeyRoutes = map[string]string{}

var eventGuards = map[string]bool{"authorizeEvent": true, "authorizeEventID": true, "authorizeEventIn": true}

type routeGroup struct {
	prefix         string
	authenticated  bool
	acceptsAPIKey  bool
	permissionized bool
}

type route struct {
	method, path string
	routeGroup
	handler string // EventHandler method name, "" for other handlers
}

func TestEveryPrivateRouteChecksAPermission(t *testing.T) {
	guarded := eventHandlersCallingGuards(t)
	routes := declaredRoutes(t, "routes.go", "series_portal_routes.go", "admin_access_routes.go", "privacy_routes.go", "offline_routes.go", "ticket_transfer_routes.go", "totp_checkin_routes.go", "integration_routes.go")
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
	routes := declaredRoutes(t, "routes.go", "series_portal_routes.go", "admin_access_routes.go", "privacy_routes.go", "offline_routes.go", "ticket_transfer_routes.go", "totp_checkin_routes.go", "integration_routes.go")
	for _, problem := range checkAPIKeyRoutes(routes, apiKeyRoutes) {
		t.Error(problem)
	}
}

func TestAPIKeyInventoryRejectsUnlistedRoute(t *testing.T) {
	const src = `package main
func register(v1 any, m any, h any) {
	v1.Get("/secret", m.AuthorizationOrKey("events.view"), h.Secret)
	keyAuth := m.AuthorizationOrKey()
	v1.Get("/alias", keyAuth, h.Alias)
	v1.Get("/session-only", m.Authorization, h.Session)
}`
	f, err := parser.ParseFile(token.NewFileSet(), "synthetic.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	routes := parseRoutes(f)
	problems := checkAPIKeyRoutes(routes, map[string]string{"GET /api/v1/session-only": "stale"})
	if len(problems) != 3 {
		t.Fatalf("got %d problems (%v), want 3 (2 unlisted + 1 stale)", len(problems), problems)
	}
	ok := checkAPIKeyRoutes(routes, map[string]string{
		"GET /api/v1/secret": "events.view",
		"GET /api/v1/alias":  "any valid key",
	})
	if len(ok) != 0 {
		t.Fatalf("unexpected problems for matching list: %v", ok)
	}
}

func checkAPIKeyRoutes(routes []route, allow map[string]string) []string {
	var problems []string
	keyed := map[string]bool{}
	for _, r := range routes {
		if !r.acceptsAPIKey {
			continue
		}
		key := r.method + " " + r.path
		keyed[key] = true
		problems = appendIfMissing(problems, allow, key)
	}
	for key := range allow {
		if !keyed[key] {
			problems = append(problems, "apiKeyRoutes lists "+key+", which does not use m.AuthorizationOrKey")
		}
	}
	return problems
}

func appendIfMissing(problems []string, allow map[string]string, key string) []string {
	if _, ok := allow[key]; ok {
		return problems
	}
	return append(problems, key+" accepts X-API-Key but is not listed in apiKeyRoutes")
}

// declaredRoutes reads the route registrations: calls like
// x.Get("/path", mw..., handler) and groups like x.Group("/p", mw...).
func declaredRoutes(t *testing.T, files ...string) []route {
	t.Helper()
	var routes []route
	for _, file := range files {
		f, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		routes = append(routes, parseRoutes(f)...)
	}
	return routes
}

func parseRoutes(f *ast.File) []route {
	var routes []route
	groups := map[string]routeGroup{"r": {}, "v1": {prefix: "/api/v1"}}
	guards := map[string]bool{}
	keyAuthVars := map[string]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if assign, ok := n.(*ast.AssignStmt); ok {
			recordGuard(guards, keyAuthVars, assign)
			recordGroup(groups, guards, keyAuthVars, assign)
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if r, ok := routeFromCall(groups, guards, keyAuthVars, call); ok {
			routes = append(routes, r)
		}
		return true
	})
	return routes
}

// recordGuard remembers variables holding a permission or key-auth middleware,
// such as usersView := m.RequirePermission(permission.UsersView).
func recordGuard(guards, keyAuthVars map[string]bool, assign *ast.AssignStmt) {
	ident, ok := assign.Lhs[0].(*ast.Ident)
	if !ok || len(assign.Rhs) != 1 {
		return
	}
	if isPermissionCall(assign.Rhs[0]) {
		guards[ident.Name] = true
	}
	if isAPIKeyAuthCall(assign.Rhs[0]) {
		keyAuthVars[ident.Name] = true
	}
}

func isPermissionCall(e ast.Expr) bool {
	return strings.HasPrefix(exprString(e), "m.RequirePermission(")
}

func isAPIKeyAuthCall(e ast.Expr) bool {
	return strings.HasPrefix(exprString(e), "m.AuthorizationOrKey(")
}

func recordGroup(groups map[string]routeGroup, guards, keyAuthVars map[string]bool, assign *ast.AssignStmt) {
	ident, ok := assign.Lhs[0].(*ast.Ident)
	if !ok || len(assign.Rhs) != 1 {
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
	g := withMiddleware(parent, guards, keyAuthVars, call.Args[1:])
	g.prefix = parent.prefix + stringArg(call.Args[0])
	groups[ident.Name] = g
}

func routeFromCall(groups map[string]routeGroup, guards, keyAuthVars map[string]bool, call *ast.CallExpr) (route, bool) {
	base, method, ok := receiverCall(call)
	parent, known := groups[base]
	httpMethods := map[string]bool{"Get": true, "Post": true, "Put": true, "Patch": true, "Delete": true}
	if !ok || !known || !httpMethods[method] || len(call.Args) < 2 {
		return route{}, false
	}
	path := strings.TrimSuffix(parent.prefix+stringArg(call.Args[0]), "/")
	r := route{method: strings.ToUpper(method), path: path, routeGroup: withMiddleware(parent, guards, keyAuthVars, call.Args[1:])}
	if sel, ok := call.Args[len(call.Args)-1].(*ast.SelectorExpr); ok && exprString(sel.X) == "h.Event" {
		r.handler = sel.Sel.Name
	}
	return r, true
}

func withMiddleware(g routeGroup, guards, keyAuthVars map[string]bool, args []ast.Expr) routeGroup {
	for _, arg := range args {
		s := exprString(arg)
		isKeyAuth := isAPIKeyAuthCall(arg) || keyAuthVars[s]
		g.acceptsAPIKey = g.acceptsAPIKey || isKeyAuth
		g.authenticated = g.authenticated || s == "m.Authorization" || isKeyAuth
		g.permissionized = g.permissionized || isPermissionCall(arg) || guards[s]
	}
	return g
}

// receiverCall splits x.Method(...) into "x" and "Method".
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

// eventHandlersCallingGuards returns the EventHandler methods whose body calls
// one of eventGuards.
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
