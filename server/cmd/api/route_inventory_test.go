package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"eventin/internal/lib/permission"
)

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

func TestEveryPublicRouteIsListed(t *testing.T) {
	res := parseAllFiles(parseGoFiles(t, nonTestGoFiles(t)...))
	for _, problem := range res.unmapped {
		t.Error(problem)
	}
	for _, problem := range checkPublicRoutes(res.routes, publicRoutes) {
		t.Error(problem)
	}
}

func TestRouteInventoryRejectsUnrecognizedGroupMethods(t *testing.T) {
	const src = `package main
func registerUnrecognized(r any, v1 any, h any) {
	r.Use(authBasePath, h.Auth)
	v1.Add([]string{"GET"}, "/added", h.Added)
	v1.Use("/used", h.Used)
	v1.Head("/headed", h.Headed)
	v1.Options("/opt", h.Opt)
	v1.Route("/routed", h.Routed)
	v1.Trace("/traced", h.Traced)
	v1.RouteChain("/chained").Get(h.Chained)
	v1.Group("/x").Add([]string{"GET"}, "/y", h.Y)
}`
	res := parseAllFiles([]*ast.File{parseSyntheticFile(t, "unrecognized.go", src)})
	assertContainsAll(t, res.unmapped, []string{
		"unmapped route registration method v1.Add",
		"unmapped route registration method v1.Use",
		"unmapped route registration method v1.Head",
		"unmapped route registration method v1.Options",
		"unmapped route registration method v1.Route",
		"unmapped route registration method v1.Trace",
		"unmapped route registration method v1.RouteChain",
		"unmapped chained route registration v1.Group().Add",
	})
	for _, msg := range res.unmapped {
		if strings.Contains(msg, "r.Use") {
			t.Fatalf("allowed authBasePath mount was flagged: %v", res.unmapped)
		}
	}
}

func TestRouteInventoryRejectsUnlistedPublicRoute(t *testing.T) {
	const src = `package main
func registerMixed(v1 any, m any, h any) {
	v1.Get("/public-ok", h.PublicOK)
	v1.Post("/forgot-auth", h.ForgotAuth)
	v1.Get("/now-private", m.Authorization, h.NowPrivate)
}`
	res := parseAllFiles([]*ast.File{parseSyntheticFile(t, "mixed.go", src)})
	problems := checkPublicRoutes(res.routes, map[string]string{
		"GET /api/v1/public-ok":   "allowed public read",
		"GET /api/v1/now-private": "stale entry",
		"GET /api/v1/gone":        "missing entry",
	})
	assertContainsAll(t, problems, []string{
		"POST /api/v1/forgot-auth has no authentication middleware",
		"publicRoutes lists GET /api/v1/now-private, which is now authenticated",
		"publicRoutes lists GET /api/v1/gone, which no longer exists",
	})
}

func checkPublicRoutes(routes []route, allow map[string]string) []string {
	var problems []string
	seen := map[string]route{}
	for _, r := range routes {
		key := r.method + " " + r.path
		seen[key] = r
		if r.authenticated {
			continue
		}
		if _, ok := allow[key]; !ok {
			problems = append(problems, key+" has no authentication middleware and is not listed in publicRoutes")
		}
	}
	for key := range allow {
		r, exists := seen[key]
		if !exists {
			problems = append(problems, "publicRoutes lists "+key+", which no longer exists")
			continue
		}
		if r.authenticated {
			problems = append(problems, "publicRoutes lists "+key+", which is now authenticated")
		}
	}
	return problems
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
	for _, p := range storefrontAuthProblems(routes) {
		t.Error(p)
	}
}

func TestStorefrontPreviewGuardCatchesBypasses(t *testing.T) {
	const src = `package main
func registerExtra(v1 any, m any, h any) {
	v1.Get("/STOREFRONT/revisions", h.Storefront.ListRevisions)
	v1.Post("/storefront/preview", h.Storefront.Preview)
	v1.Post("/storefront/preview", h.Storefront.Preview)
	v1.Post("/storefront/revisions/:number/preview", m.Authorization, m.RequirePermission(permission.StorefrontEdit), h.Storefront.CreatePreview)
}`
	res := parseAllFiles([]*ast.File{parseSyntheticFile(t, "extra_sf.go", src)})
	problems := storefrontAuthProblems(res.routes)
	assertContainsAll(t, problems, []string{
		"GET /api/v1/STOREFRONT/revisions",
		"POST /api/v1/storefront/preview is registered more than once",
		"unexpected posture for POST /api/v1/storefront/revisions/:number/preview",
	})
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
		lowerPath := strings.ToLower(r.path)
		if lowerPath != "/api/v1/storefront" && !strings.HasPrefix(lowerPath, "/api/v1/storefront/") {
			continue
		}
		key := r.method + " " + r.path
		lowerKey := r.method + " " + lowerPath
		counts[lowerKey]++
		byKey[lowerKey] = r
		if lowerKey == publicPreview {
			if r.authenticated || r.acceptsAPIKey {
				problems = append(problems, key+" must remain public without session or API key auth")
			}
			continue
		}
		if !r.authenticated {
			problems = append(problems, key+" is an unauthenticated storefront route; only "+publicPreview+" may be public")
		}
	}
	for lowerKey, count := range counts {
		if count > 1 {
			problems = append(problems, byKey[lowerKey].method+" "+byKey[lowerKey].path+" is registered more than once under /api/v1/storefront")
		}
	}
	if _, ok := byKey[publicPreview]; !ok {
		problems = append(problems, "missing expected route "+publicPreview)
	}
	mint, ok := byKey[mintPreview]
	if !ok || !mint.authenticated || !mint.permissionized || !mint.acceptsAPIKey || mint.apiKeyScopes != permission.StorefrontEdit {
		problems = append(problems, "unexpected posture for "+mintPreview)
	}
	return problems
}
