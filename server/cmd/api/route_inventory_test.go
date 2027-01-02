package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"eventin/internal/lib/permission"
)

// signedInOnly lists the routes that need only a signed-in user, each with
// where its access is actually scoped. Anything else behind m.Authorization
// must use m.RequirePermission or call authorizeEvent in its handler.
var signedInOnly = map[string]string{
	"ALL /mcp":                                     "requires a valid API key via RequireAPIKey; each tool checks its own REST route permission",
	"GET /api/v1/installation":                     "any signed-in user or valid API key may read installation info and its own effective scopes",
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

// apiKeyRoutes lists every route that accepts X-API-Key via AuthorizationOrKey
// or RequireAPIKey, mapped to its canonical sorted comma-separated scope list
// ("" when any valid key is accepted).
var apiKeyRoutes = map[string]string{
	"ALL /mcp":                       "",
	"GET /api/v1/installation":       "",
	"GET /api/v1/manage/events":      permission.EventsView,
	"GET /api/v1/events/:id/summary": permission.EventsView,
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
	v1.All("/zz-req", m.RequireAPIKey(), h.Req)
}`
	)
	f1 := parseSyntheticFile(t, "synthetic_routes.go", routeSrc)
	f2 := parseSyntheticFile(t, "synthetic_extra.go", otherFileSrc)

	problems := checkAPIKeyFiles([]*ast.File{f1, f2}, map[string]string{
		"GET /api/v1/session-only": "events.view",
		"GET /api/v1/secret":       "attendees.view",
	})
	mustContain := []string{
		"GET /api/v1/secret scope mismatch",
		"GET /api/v1/alias accepts X-API-Key",
		"ALL /api/v1/zz-all accepts X-API-Key",
		"ALL /api/v1/zz-req accepts X-API-Key",
		"unmapped API key auth passed to Use",
		"apiKeyRoutes lists GET /api/v1/session-only",
	}
	assertContainsAll(t, problems, mustContain)

	ok := checkAPIKeyFiles([]*ast.File{f1}, map[string]string{
		"GET /api/v1/secret": "events.view",
		"GET /api/v1/alias":  "",
	})
	if len(ok) != 0 {
		t.Fatalf("unexpected problems for matching list: %v", ok)
	}
}

func TestAPIKeyInventoryCatchesMethodValuesAndForwardedGroups(t *testing.T) {
	const (
		callerSrc = `package main
func registerCaller(v1 any, m any, h any) {
	auth := m.AuthorizationOrKey
	v1.Get("/mv", auth(permission.EventsView), h.MV)
	ka := auth()
	v1.Get("/mv-alias", ka, h.MVAlias)
	reqKey := m.RequireAPIKey
	v1.All("/mv-req", reqKey(), h.MVReq)
	keyed := v1.Group("/passed", m.AuthorizationOrKey(permission.EventsView))
	registerChild(keyed, h)
	ext := v1.Group("/ext", m.AuthorizationOrKey())
	unknownRegister(ext, h)
	unused := m.AuthorizationOrKey
	_ = unused
	passAuth(m.AuthorizationOrKey)
}`
		calleeSrc = `package main
func registerChild(g any, h any) {
	g.Get("/items", h.Items)
}`
	)
	f1 := parseSyntheticFile(t, "caller.go", callerSrc)
	f2 := parseSyntheticFile(t, "callee.go", calleeSrc)

	problems := checkAPIKeyFiles([]*ast.File{f1, f2}, map[string]string{})
	mustContain := []string{
		"GET /api/v1/mv accepts X-API-Key",
		"GET /api/v1/mv-alias accepts X-API-Key",
		"ALL /api/v1/mv-req accepts X-API-Key",
		"GET /api/v1/passed/items accepts X-API-Key",
		"unmapped keyed group passed to unknown function unknownRegister",
		"unmapped API key auth method value unused",
		"unmapped API key auth passed to passAuth",
	}
	assertContainsAll(t, problems, mustContain)
}

func TestAPIKeyInventoryCatchesBypassShapes(t *testing.T) {
	const src = `package main
var pkgAuth = m.AuthorizationOrKey()

func registerBypasses(v1 any, m any, h any, pkg any) {
	keyed := v1.Group("/k", m.AuthorizationOrKey(permission.EventsView))
	pkg.Register(keyed, h)
	h.Register(keyed)
	func(g any) { g.Get("/anon", h.Anon) }(keyed)

	aliased := keyed
	aliased.Get("/aliased", h.Aliased)
	var varAliased = keyed
	varAliased.Get("/var-aliased", h.VarAliased)

	keyed.Group("/chained").Get("/c", h.Chained)
	keyed.Add([]string{"GET"}, "/added", h.Added)
	keyed.Head("/headed", h.Headed)
	keyed.Route("/routed", h.Routed)

	holder := struct{ g any }{g: keyed}
	_ = holder
	var box struct{ g any }
	box.g = keyed
	unknownForward(keyed.Group("/inline-forward"))
}`
	f := parseSyntheticFile(t, "bypasses.go", src)
	problems := checkAPIKeyFiles([]*ast.File{f}, map[string]string{})
	mustContain := []string{
		"unmapped package-level API key auth pkgAuth",
		"unmapped keyed group passed to pkg.Register",
		"unmapped keyed group passed to h.Register",
		"unmapped keyed group passed to anonymous function",
		"GET /api/v1/k/aliased accepts X-API-Key",
		"GET /api/v1/k/var-aliased accepts X-API-Key",
		"unmapped chained keyed group call",
		"unmapped keyed group method keyed.Add",
		"unmapped keyed group method keyed.Head",
		"unmapped keyed group method keyed.Route",
		"unmapped use of keyed group keyed",
		"unmapped keyed group method keyed.Group",
	}
	assertContainsAll(t, problems, mustContain)
}

func TestAPIKeyInventoryAllowsRegisteredKeyedGroup(t *testing.T) {
	const src = `package main
func registerStorefront(v1 any, m any, h any) {
	keyed := v1.Group("/storefront", m.AuthorizationOrKey(permission.EventsView))
	keyed.Get("/a", h.A)
	sub := keyed.Group("/sub")
	sub.Get("/b", h.B)
}`
	f := parseSyntheticFile(t, "storefront_ok.go", src)
	problems := checkAPIKeyFiles([]*ast.File{f}, map[string]string{
		"GET /api/v1/storefront/a":     "events.view",
		"GET /api/v1/storefront/sub/b": "events.view",
	})
	if len(problems) != 0 {
		t.Fatalf("unexpected problems for registered keyed group: %v", problems)
	}
}

func parseSyntheticFile(t *testing.T, name, src string) *ast.File {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), name, src, 0)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func assertContainsAll(t *testing.T, problems, want []string) {
	t.Helper()
	joined := strings.Join(problems, "\n")
	for _, w := range want {
		if !strings.Contains(joined, w) {
			t.Errorf("missing expected problem %q in:\n%s", w, joined)
		}
	}
}

func checkAPIKeyFiles(files []*ast.File, allow map[string]string) []string {
	res := parseAllFiles(files)
	problems := append([]string(nil), res.unmapped...)
	keyed := map[string]bool{}
	for _, r := range res.routes {
		if !r.acceptsAPIKey {
			continue
		}
		key := r.method + " " + r.path
		keyed[key] = true
		problems = appendKeyRouteProblem(problems, allow, key, r.apiKeyScopes)
	}
	for key := range allow {
		if !keyed[key] {
			problems = append(problems, "apiKeyRoutes lists "+key+", which does not use AuthorizationOrKey or RequireAPIKey")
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

func TestStorefrontPreviewRouteAuthPosture(t *testing.T) {
	routes := declaredRoutes(t, nonTestGoFiles(t)...)
	assertStorefrontRoutesGuard(t, routes)
}

func TestStorefrontPreviewGuardCatchesExtraPublicRoute(t *testing.T) {
	const src = `package main
func registerExtra(v1 any, h any) {
	v1.Get("/storefront/revisions", h.Storefront.ListRevisions)
	v1.Post("/storefront/preview", h.Storefront.Preview)
}`
	res := parseAllFiles([]*ast.File{parseSyntheticFile(t, "extra_sf.go", src)})
	problems := storefrontAuthProblems(res.routes)
	assertContainsAll(t, problems, []string{"GET /api/v1/storefront/revisions"})
}

func assertStorefrontRoutesGuard(t *testing.T, routes []route) {
	t.Helper()
	if problems := storefrontAuthProblems(routes); len(problems) > 0 {
		for _, p := range problems {
			t.Error(p)
		}
	}
}

func storefrontAuthProblems(routes []route) []string {
	const (
		publicPreview = "POST /api/v1/storefront/preview"
		mintPreview   = "POST /api/v1/storefront/revisions/:number/preview"
	)
	var problems []string
	counts := map[string]int{}
	byKey := map[string]route{}
	for _, r := range routes {
		if r.path != "/api/v1/storefront" && !strings.HasPrefix(r.path, "/api/v1/storefront/") {
			continue
		}
		key := r.method + " " + r.path
		counts[key]++
		byKey[key] = r
		if key == publicPreview {
			if r.authenticated || r.acceptsAPIKey {
				problems = append(problems, key+" must remain public without session or API key auth")
			}
			continue
		}
		if !r.authenticated {
			problems = append(problems, key+" is an unauthenticated storefront route; only "+publicPreview+" may be public")
		}
	}
	for key, count := range counts {
		if count > 1 {
			problems = append(problems, key+" is registered more than once under /api/v1/storefront")
		}
	}
	if _, ok := byKey[publicPreview]; !ok {
		problems = append(problems, "missing expected route "+publicPreview)
	}
	mint, ok := byKey[mintPreview]
	if !ok || !mint.authenticated || !mint.permissionized || mint.acceptsAPIKey {
		problems = append(problems, "unexpected posture for "+mintPreview)
	}
	return problems
}
