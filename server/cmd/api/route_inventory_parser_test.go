package main

import (
	"fmt"
	"go/ast"
	"slices"
	"strings"

	"eventin/internal/lib/permission"
)

var (
	eventGuards      = map[string]bool{"authorizeEvent": true, "authorizeEventID": true, "authorizeEventIn": true}
	routeHTTPMethod  = map[string]bool{"Get": true, "Post": true, "Put": true, "Patch": true, "Delete": true, "All": true}
	apiKeyAuthMethod = map[string]bool{"AuthorizationOrKey": true, "RequireAPIKey": true}
	scopeConstValue  = map[string]string{
		"permission.EventsView":        permission.EventsView,
		"permission.EventsEdit":        permission.EventsEdit,
		"permission.StorefrontEdit":    permission.StorefrontEdit,
		"permission.StorefrontPublish": permission.StorefrontPublish,
	}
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

type parseScope struct {
	funcs             map[string]*ast.FuncDecl
	groups            map[string]routeGroup
	guards            map[string]bool
	keyAuthMethods    map[string]bool
	keyAuthVars       map[string]string
	varCalls          map[string]*ast.CallExpr
	mappedCalls       map[*ast.CallExpr]bool
	mappedMethodVars  map[string]bool
	methodValueExprs  map[*ast.SelectorExpr]bool
	mappedGroupIdents map[*ast.Ident]bool
	active            map[string]bool
}

func newParseScope(funcs map[string]*ast.FuncDecl, groups map[string]routeGroup, active map[string]bool) *parseScope {
	return &parseScope{
		funcs:             funcs,
		groups:            groups,
		guards:            map[string]bool{},
		keyAuthMethods:    map[string]bool{},
		keyAuthVars:       map[string]string{},
		varCalls:          map[string]*ast.CallExpr{},
		mappedCalls:       map[*ast.CallExpr]bool{},
		mappedMethodVars:  map[string]bool{},
		methodValueExprs:  map[*ast.SelectorExpr]bool{},
		mappedGroupIdents: map[*ast.Ident]bool{},
		active:            active,
	}
}

func defaultGroups() map[string]routeGroup {
	return map[string]routeGroup{"r": {}, "v1": {prefix: "/api/v1"}}
}

func indexFuncs(files []*ast.File) map[string]*ast.FuncDecl {
	funcs := map[string]*ast.FuncDecl{}
	for _, f := range files {
		for _, decl := range f.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil {
				funcs[fn.Name.Name] = fn
			}
		}
	}
	return funcs
}

func parseAllFiles(files []*ast.File) parsedFileResult {
	funcs := indexFuncs(files)
	var out parsedFileResult
	for _, f := range files {
		for _, decl := range f.Decls {
			if gd, ok := decl.(*ast.GenDecl); ok {
				out.unmapped = append(out.unmapped, checkPackageDecls(gd)...)
				continue
			}
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			res := parseFunc(fn, funcs, defaultGroups(), map[string]bool{})
			out.routes = append(out.routes, res.routes...)
			out.unmapped = append(out.unmapped, res.unmapped...)
		}
	}
	return out
}

func checkPackageDecls(gd *ast.GenDecl) []string {
	var unmapped []string
	for _, spec := range gd.Specs {
		vs, ok := spec.(*ast.ValueSpec)
		if !ok {
			continue
		}
		for _, val := range vs.Values {
			if exprMentionsAPIKeyAuth(val) {
				unmapped = append(unmapped, "unmapped package-level API key auth "+valueSpecName(vs))
			}
		}
	}
	return unmapped
}

func parseFunc(fn *ast.FuncDecl, funcs map[string]*ast.FuncDecl, groups map[string]routeGroup, active map[string]bool) parsedFileResult {
	sc := newParseScope(funcs, groups, active)
	var out parsedFileResult
	callFunSel := map[*ast.SelectorExpr]bool{}
	callFunArg := map[*ast.CallExpr]bool{}

	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.AssignStmt:
			sc.recordGuard(node)
			sc.recordGroupOrAlias(node, callFunArg)
		case *ast.ValueSpec:
			sc.recordValueGuardOrAlias(node, callFunArg)
		case *ast.CallExpr:
			if sel, ok := node.Fun.(*ast.SelectorExpr); ok {
				callFunSel[sel] = true
			}
			sc.inspectCall(node, callFunArg, &out)
		}
		return true
	})

	sc.collectUnmapped(fn.Body, callFunSel, &out)
	return out
}

func (sc *parseScope) inspectCall(call *ast.CallExpr, callFunArg map[*ast.CallExpr]bool, out *parsedFileResult) {
	if r, ok := sc.routeFromCall(call); ok {
		out.routes = append(out.routes, r)
		return
	}
	if sc.isUseWithAPIKey(call) {
		out.unmapped = append(out.unmapped, "unmapped API key auth passed to Use")
		return
	}
	if sc.isChainedKeyedGroupCall(call) {
		out.unmapped = append(out.unmapped, "unmapped chained keyed group call")
		return
	}
	if name, ok := sc.chainedGroupCall(call); ok {
		out.unmapped = append(out.unmapped, "unmapped chained route registration "+name)
		return
	}
	if sc.isUnrecognizedKeyedGroupMethod(call, callFunArg, out) {
		return
	}
	if sc.isUnrecognizedGroupMethod(call, callFunArg, out) {
		return
	}
	// Assigned Group calls are already tracked by recordGroupOrAliasExpr.
	if callFunArg[call] {
		return
	}
	sc.inspectForwardedCall(call, out)
}

func (sc *parseScope) isChainedKeyedGroupCall(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	inner, ok := sel.X.(*ast.CallExpr)
	if !ok {
		return false
	}
	base, method, ok := receiverCall(inner)
	if !ok || method != "Group" {
		return false
	}
	if g, known := sc.groups[base]; known && g.acceptsAPIKey {
		return true
	}
	for _, arg := range inner.Args[1:] {
		if sc.isAPIKeyArg(arg) {
			return true
		}
	}
	return false
}

func (sc *parseScope) isUnrecognizedKeyedGroupMethod(call *ast.CallExpr, callFunArg map[*ast.CallExpr]bool, out *parsedFileResult) bool {
	base, method, ok := receiverCall(call)
	if !ok {
		return false
	}
	g, known := sc.groups[base]
	if !known || !g.acceptsAPIKey {
		return false
	}
	sc.markReceiverIdent(call)
	if method == "Group" && callFunArg[call] {
		return true
	}
	out.unmapped = append(out.unmapped, "unmapped keyed group method "+base+"."+method)
	return true
}

func (sc *parseScope) inspectForwardedCall(call *ast.CallExpr, out *parsedFileResult) {
	calleeName, ok := callIdentName(call.Fun)
	if !ok {
		sc.flagOpaqueCallArgs(call, out)
		return
	}
	for _, arg := range call.Args {
		if sc.isAPIKeyArg(arg) {
			out.unmapped = append(out.unmapped, "unmapped API key auth passed to "+calleeName)
		}
	}
	bindings := sc.keyedGroupBindings(call.Args)
	if len(bindings) == 0 {
		return
	}
	callee, known := sc.funcs[calleeName]
	if !known {
		out.unmapped = append(out.unmapped, "unmapped keyed group passed to unknown function "+calleeName)
		return
	}
	childGroups := defaultGroups()
	var parts []string
	for _, b := range bindings {
		name := paramNameAt(callee, b.index)
		if name == "" {
			out.unmapped = append(out.unmapped, "unmapped keyed group passed to "+calleeName)
			continue
		}
		sc.mappedGroupIdents[b.ident] = true
		childGroups[name] = b.group
		parts = append(parts, fmt.Sprintf("%s=%s:%s", name, b.group.prefix, b.group.apiKeyScopes))
	}
	slices.Sort(parts)
	key := calleeName + "|" + strings.Join(parts, ",")
	if sc.active[key] {
		return
	}
	sc.active[key] = true
	nested := parseFunc(callee, sc.funcs, childGroups, sc.active)
	delete(sc.active, key)
	out.routes = append(out.routes, nested.routes...)
	out.unmapped = append(out.unmapped, nested.unmapped...)
}

func (sc *parseScope) flagOpaqueCallArgs(call *ast.CallExpr, out *parsedFileResult) {
	label := opaqueCalleeLabel(call.Fun)
	for _, arg := range call.Args {
		if sc.isAPIKeyArg(arg) {
			out.unmapped = append(out.unmapped, "unmapped API key auth passed to "+label)
		}
		if id, ok := arg.(*ast.Ident); ok && sc.groups[id.Name].acceptsAPIKey {
			sc.mappedGroupIdents[id] = true
			out.unmapped = append(out.unmapped, "unmapped keyed group passed to "+label)
		}
	}
}

type groupBinding struct {
	index int
	ident *ast.Ident
	group routeGroup
}

func (sc *parseScope) keyedGroupBindings(args []ast.Expr) []groupBinding {
	var bindings []groupBinding
	for i, arg := range args {
		id, ok := arg.(*ast.Ident)
		if !ok {
			continue
		}
		if g, known := sc.groups[id.Name]; known && g.acceptsAPIKey {
			bindings = append(bindings, groupBinding{index: i, ident: id, group: g})
		}
	}
	return bindings
}

func (sc *parseScope) collectUnmapped(body *ast.BlockStmt, callFunSel map[*ast.SelectorExpr]bool, out *parsedFileResult) {
	ast.Inspect(body, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok && isAPIKeySelector(sel) && !callFunSel[sel] && !sc.methodValueExprs[sel] {
			out.unmapped = append(out.unmapped, "unmapped "+sel.Sel.Name+" method value")
		}
		if call, ok := n.(*ast.CallExpr); ok && sc.isAPIKeyAuthCall(call) && !sc.mappedCalls[call] {
			out.unmapped = append(out.unmapped, "unmapped "+apiKeyCallLabel(call)+" call")
		}
		if id, ok := n.(*ast.Ident); ok && sc.groups[id.Name].acceptsAPIKey && !sc.mappedGroupIdents[id] {
			out.unmapped = append(out.unmapped, "unmapped use of keyed group "+id.Name)
		}
		return true
	})
	for name := range sc.keyAuthMethods {
		if !sc.mappedMethodVars[name] {
			out.unmapped = append(out.unmapped, "unmapped API key auth method value "+name)
		}
	}
}

func (sc *parseScope) recordGuard(assign *ast.AssignStmt) {
	if len(assign.Rhs) != 1 {
		return
	}
	ident, ok := assign.Lhs[0].(*ast.Ident)
	if !ok {
		return
	}
	sc.recordGuardExpr(ident.Name, assign.Rhs[0])
}

func (sc *parseScope) recordValueGuardOrAlias(spec *ast.ValueSpec, callFunArg map[*ast.CallExpr]bool) {
	if len(spec.Names) != 1 || len(spec.Values) != 1 {
		return
	}
	sc.recordGuardExpr(spec.Names[0].Name, spec.Values[0])
	sc.recordGroupOrAliasExpr(spec.Names[0], spec.Values[0], callFunArg)
}

func (sc *parseScope) recordGuardExpr(name string, rhs ast.Expr) {
	if isPermissionCall(rhs) {
		sc.guards[name] = true
	}
	if sel, ok := rhs.(*ast.SelectorExpr); ok && isAPIKeySelector(sel) {
		sc.keyAuthMethods[name] = true
		sc.methodValueExprs[sel] = true
		return
	}
	if sc.keyAuthMethods[exprString(rhs)] {
		sc.keyAuthMethods[name] = true
		return
	}
	call, ok := rhs.(*ast.CallExpr)
	if !ok || !sc.isAPIKeyAuthCall(call) {
		return
	}
	sc.keyAuthVars[name] = canonicalScopes(call.Args)
	sc.varCalls[name] = call
}

func (sc *parseScope) recordGroupOrAlias(assign *ast.AssignStmt, callFunArg map[*ast.CallExpr]bool) {
	if len(assign.Rhs) != 1 {
		return
	}
	ident, ok := assign.Lhs[0].(*ast.Ident)
	if !ok {
		return
	}
	sc.recordGroupOrAliasExpr(ident, assign.Rhs[0], callFunArg)
}

func (sc *parseScope) recordGroupOrAliasExpr(lhs *ast.Ident, rhs ast.Expr, callFunArg map[*ast.CallExpr]bool) {
	if src, ok := rhs.(*ast.Ident); ok {
		if g, known := sc.groups[src.Name]; known && g.acceptsAPIKey {
			sc.groups[lhs.Name] = g
			sc.mappedGroupIdents[lhs] = true
			sc.mappedGroupIdents[src] = true
		}
		return
	}
	call, ok := rhs.(*ast.CallExpr)
	if !ok {
		return
	}
	base, method, ok := receiverCall(call)
	parent, known := sc.groups[base]
	if !ok || !known || method != "Group" || len(call.Args) == 0 {
		return
	}
	g := sc.withMiddleware(parent, call.Args[1:])
	g.prefix = parent.prefix + stringArg(call.Args[0])
	sc.groups[lhs.Name] = g
	sc.markReceiverIdent(call)
	if g.acceptsAPIKey {
		sc.mappedGroupIdents[lhs] = true
	}
	callFunArg[call] = true
}

func (sc *parseScope) routeFromCall(call *ast.CallExpr) (route, bool) {
	base, method, ok := receiverCall(call)
	parent, known := sc.groups[base]
	if !ok || !known || !routeHTTPMethod[method] || len(call.Args) < 2 {
		return route{}, false
	}
	path := strings.TrimSuffix(parent.prefix+stringArg(call.Args[0]), "/")
	r := route{method: strings.ToUpper(method), path: path, routeGroup: sc.withMiddleware(parent, call.Args[1:])}
	if sel, ok := call.Args[len(call.Args)-1].(*ast.SelectorExpr); ok && exprString(sel.X) == "h.Event" {
		r.handler = sel.Sel.Name
	}
	sc.markReceiverIdent(call)
	return r, true
}

func (sc *parseScope) markReceiverIdent(call *ast.CallExpr) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return
	}
	if id, ok := sel.X.(*ast.Ident); ok {
		sc.mappedGroupIdents[id] = true
	}
}

func (sc *parseScope) withMiddleware(g routeGroup, args []ast.Expr) routeGroup {
	for _, arg := range args {
		s := exprString(arg)
		g.permissionized = g.permissionized || isPermissionCall(arg) || sc.guards[s]
		g.authenticated = g.authenticated || s == "m.Authorization"
		if call, ok := arg.(*ast.CallExpr); ok && sc.isAPIKeyAuthCall(call) {
			g.acceptsAPIKey = true
			g.authenticated = true
			g.apiKeyScopes = canonicalScopes(call.Args)
			sc.mappedCalls[call] = true
			sc.markMethodVar(call)
			continue
		}
		if scopes, ok := sc.keyAuthVars[s]; ok {
			g.acceptsAPIKey = true
			g.authenticated = true
			g.apiKeyScopes = scopes
			orig := sc.varCalls[s]
			sc.mappedCalls[orig] = true
			sc.markMethodVar(orig)
		}
	}
	return g
}

func (sc *parseScope) markMethodVar(call *ast.CallExpr) {
	if ident, ok := call.Fun.(*ast.Ident); ok && sc.keyAuthMethods[ident.Name] {
		sc.mappedMethodVars[ident.Name] = true
	}
}

func (sc *parseScope) isAPIKeyAuthCall(e ast.Expr) bool {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return false
	}
	if sel, ok := call.Fun.(*ast.SelectorExpr); ok && apiKeyAuthMethod[sel.Sel.Name] {
		return true
	}
	ident, ok := call.Fun.(*ast.Ident)
	return ok && sc.keyAuthMethods[ident.Name]
}

func (sc *parseScope) isAPIKeyArg(arg ast.Expr) bool {
	if sel, ok := arg.(*ast.SelectorExpr); ok && isAPIKeySelector(sel) {
		return true
	}
	s := exprString(arg)
	if _, isVar := sc.keyAuthVars[s]; isVar {
		return true
	}
	if sc.keyAuthMethods[s] {
		return true
	}
	return sc.isAPIKeyAuthCall(arg)
}

func (sc *parseScope) isUseWithAPIKey(call *ast.CallExpr) bool {
	_, method, ok := receiverCall(call)
	if !ok || method != "Use" {
		return false
	}
	for _, arg := range call.Args {
		if sc.isAPIKeyArg(arg) {
			return true
		}
	}
	return false
}
