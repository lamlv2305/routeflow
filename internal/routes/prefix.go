package routes

import (
	"go/ast"
	"go/types"
	"sort"
	"strings"

	"routeflow/internal/load"
)

// Router is one possible prefix + middleware a router value may carry.
type Router struct {
	Prefix string
	MW     []ast.Expr // outer first
}

func (r Router) key() string {
	parts := []string{r.Prefix}
	for _, m := range r.MW {
		parts = append(parts, types.ExprString(m))
	}
	return strings.Join(parts, "\x00")
}

// State maps router-holding objects (vars, fields, params) to the routers they may hold.
type State struct {
	ByObj   map[types.Object][]Router
	use     map[types.Object][]ast.Expr
	mounted map[types.Object]bool // sub-routers mounted under a prefix; their bare root is not served
}

const maxPasses = 20

// Propagate runs the prefix/middleware fixpoint over the whole module.
func Propagate(p *load.Program) *State {
	s := &State{ByObj: map[types.Object][]Router{}, use: map[types.Object][]ast.Expr{}, mounted: map[types.Object]bool{}}
	// Pre-pass: Use(...) calls, collected once.
	// ponytail: Use applies to every route on that router regardless of statement order.
	eachCall(p, func(pkg *load.Package, call *ast.CallExpr) {
		fn, recv := Callee(pkg.Info, call)
		if recv == nil || !isUse(fn) {
			return
		}
		if obj := objOf(pkg.Info, recv); obj != nil {
			s.use[obj] = append(s.use[obj], call.Args...)
		}
	})
	for pass := 0; ; pass++ {
		if pass == maxPasses {
			p.Warn(0, "router prefix propagation did not settle after %d passes", maxPasses)
			break
		}
		next := map[types.Object][]Router{}
		s.collect(p, next)
		if sameState(s.ByObj, next) {
			break
		}
		s.ByObj = next
	}
	return s
}

func eachCall(p *load.Program, f func(*load.Package, *ast.CallExpr)) {
	for _, pkg := range p.Pkgs {
		for _, file := range pkg.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				if c, ok := n.(*ast.CallExpr); ok {
					f(pkg, c)
				}
				return true
			})
		}
	}
}

func addRouters(m map[types.Object][]Router, obj types.Object, rs []Router) {
	if obj == nil || len(rs) == 0 {
		return
	}
	seen := map[string]bool{}
	for _, r := range m[obj] {
		seen[r.key()] = true
	}
	for _, r := range rs {
		if !seen[r.key()] {
			seen[r.key()] = true
			m[obj] = append(m[obj], r)
		}
	}
}

func (s *State) collect(p *load.Program, next map[types.Object][]Router) {
	for _, pkg := range p.Pkgs {
		info := pkg.Info
		for _, file := range pkg.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.AssignStmt:
					if len(n.Lhs) == len(n.Rhs) {
						for i := range n.Lhs {
							addRouters(next, objOf(info, n.Lhs[i]), s.Of(pkg, n.Rhs[i]))
						}
					}
				case *ast.ValueSpec:
					if len(n.Names) == len(n.Values) {
						for i, name := range n.Names {
							addRouters(next, info.Defs[name], s.Of(pkg, n.Values[i]))
						}
					}
				case *ast.KeyValueExpr:
					if id, ok := n.Key.(*ast.Ident); ok {
						if v, ok := info.Uses[id].(*types.Var); ok && v.IsField() {
							addRouters(next, v, s.Of(pkg, n.Value))
						}
					}
				case *ast.CallExpr:
					s.collectCall(p, pkg, n, next)
				}
				return true
			})
		}
	}
}

func (s *State) collectCall(p *load.Program, pkg *load.Package, call *ast.CallExpr, next map[types.Object][]Router) {
	fn, recv := Callee(pkg.Info, call)
	// Router passed to a module func: the param inherits it.
	if node := p.FuncOf(fn); node != nil && node.Sig != nil {
		params := node.Sig.Params()
		for i, a := range call.Args {
			if i < params.Len() {
				addRouters(next, params.At(i), s.Of(pkg, a))
			}
		}
	}
	// chi: r.Route("/x", func(r chi.Router){...}) gives the literal's param the sub-router.
	if g, ok := matchGroup(fn); ok && recv != nil && g.FuncArg >= 0 {
		if lit, ok := ast.Unparen(argAt(call.Args, g.FuncArg)).(*ast.FuncLit); ok {
			if ps := lit.Type.Params.List; len(ps) > 0 && len(ps[0].Names) > 0 {
				addRouters(next, pkg.Info.Defs[ps[0].Names[0]], s.derive(pkg, call, recv, g))
			}
		}
	}
	// chi: r.Mount("/x", sub).
	if m, ok := matchMount(fn); ok && recv != nil {
		if q, sub := argAt(call.Args, m.PrefixArg), argAt(call.Args, m.SubArg); q != nil && sub != nil {
			s.mount(pkg, recv, q, sub, next)
		}
	}
	// X.Handle("/x/", http.StripPrefix("/x", sub)) mounts sub under X's prefix + "/x".
	if rule, ok := Match(fn); ok && rule.Router == "nethttp" && recv != nil {
		h, _ := ast.Unparen(argAt(call.Args, rule.HandlerArg)).(*ast.CallExpr)
		if h == nil {
			return
		}
		hfn, _ := Callee(pkg.Info, h)
		if hfn == nil || pkgPath(hfn) != httpPkg || hfn.Name() != "StripPrefix" || len(h.Args) != 2 {
			return
		}
		s.mount(pkg, recv, h.Args[0], h.Args[1], next)
	}
}

// mount serves sub under recv's prefix + the constant q.
func (s *State) mount(pkg *load.Package, recv, q, sub ast.Expr, next map[types.Object][]Router) {
	v, ok := ConstString(pkg.Info, q)
	if !ok {
		return
	}
	var rs []Router
	for _, r := range s.Of(pkg, recv) {
		rs = append(rs, Router{Prefix: JoinPath(r.Prefix, v), MW: r.MW})
	}
	obj := objOf(pkg.Info, sub)
	if obj != nil {
		s.mounted[obj] = true
	}
	addRouters(next, obj, rs)
}

// objOf returns the var, field or param object an expression names.
func objOf(info *types.Info, e ast.Expr) types.Object {
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		if o := info.Defs[e]; o != nil {
			return o
		}
		return info.Uses[e]
	case *ast.SelectorExpr:
		if sel, ok := info.Selections[e]; ok {
			if sel.Kind() == types.FieldVal {
				return sel.Obj()
			}
			return nil
		}
		return info.Uses[e.Sel] // qualified pkg.Var
	case *ast.StarExpr:
		return objOf(info, e.X)
	case *ast.UnaryExpr:
		return objOf(info, e.X)
	}
	return nil
}

// Of returns the routers an expression may hold.
func (s *State) Of(pkg *load.Package, e ast.Expr) []Router {
	e = ast.Unparen(e)
	switch x := e.(type) {
	case *ast.UnaryExpr:
		return s.Of(pkg, x.X)
	case *ast.StarExpr:
		return s.Of(pkg, x.X)
	case *ast.CallExpr:
		fn, recv := Callee(pkg.Info, x)
		if isCtor(fn) {
			return []Router{{}}
		}
		if g, ok := matchGroup(fn); ok && recv != nil {
			return s.derive(pkg, x, recv, g)
		}
		if recv != nil && isUse(fn) { // g.Use(mw).GET(...): the chain carries the middleware
			var out []Router
			for _, r := range s.Of(pkg, recv) {
				out = append(out, Router{Prefix: r.Prefix, MW: concat(r.MW, x.Args)})
			}
			return out
		}
		if _, ok := Match(fn); ok && recv != nil { // g.POST(...).POST(...): registration returns its router
			return s.Of(pkg, recv)
		}
		return nil
	}
	obj := objOf(pkg.Info, e)
	if obj == nil {
		return nil
	}
	rs := s.ByObj[obj]
	if s.mounted[obj] && len(rs) > 1 {
		var kept []Router
		for _, r := range rs {
			if r.Prefix != "" || len(r.MW) > 0 {
				kept = append(kept, r)
			}
		}
		rs = kept
	}
	if mw := s.use[obj]; len(mw) > 0 {
		out := make([]Router, len(rs))
		for i, r := range rs {
			out[i] = Router{Prefix: r.Prefix, MW: concat(r.MW, mw)}
		}
		return out
	}
	return rs
}

// derive returns the sub-routers a group call makes from its receiver.
func (s *State) derive(pkg *load.Package, call *ast.CallExpr, recv ast.Expr, g GroupRule) []Router {
	prefix, hasPrefix := "", g.PrefixArg >= 0
	if hasPrefix {
		v, ok := ConstString(pkg.Info, argAt(call.Args, g.PrefixArg))
		if !ok {
			return nil
		}
		prefix = v
	}
	var mw []ast.Expr
	if g.MWFrom >= 0 && g.MWFrom < len(call.Args) {
		mw = call.Args[g.MWFrom:]
	}
	var out []Router
	for _, r := range s.Of(pkg, recv) {
		p := r.Prefix
		if hasPrefix {
			p = JoinPath(p, prefix)
		}
		out = append(out, Router{Prefix: p, MW: concat(r.MW, mw)})
	}
	return out
}

func concat(a, b []ast.Expr) []ast.Expr {
	out := make([]ast.Expr, 0, len(a)+len(b))
	return append(append(out, a...), b...)
}

func sameState(a, b map[types.Object][]Router) bool {
	if len(a) != len(b) {
		return false
	}
	for k, ra := range a {
		rb, ok := b[k]
		if !ok || len(ra) != len(rb) {
			return false
		}
		ka, kb := keys(ra), keys(rb)
		for i := range ka {
			if ka[i] != kb[i] {
				return false
			}
		}
	}
	return true
}

func keys(rs []Router) []string {
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = r.key()
	}
	sort.Strings(out)
	return out
}

// JoinPath joins a router prefix and a route path.
func JoinPath(prefix, p string) string {
	if p == "" {
		if prefix == "" {
			return "/"
		}
		return prefix
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return strings.TrimSuffix(prefix, "/") + p
}
