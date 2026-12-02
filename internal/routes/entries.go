package routes

import (
	"go/ast"
	"go/constant"
	"go/types"
	"reflect"
	"slices"
	"sort"
	"strings"

	"routeflow/internal/load"
	"routeflow/internal/model"
	"routeflow/internal/rules"
)

// ConsumerRule and JobRule come from the plugin contract.
type (
	ConsumerRule = rules.Consumer
	JobRule      = rules.Job
)

// analyzer gives plugin hooks access to the resolution helpers of this package.
type analyzer struct{ p *load.Program }

func (a analyzer) Strings(pkg *load.Package, e ast.Expr) []string { return Strings(a.p, pkg, e) }

// DiscoverEntries finds message consumers and scheduled jobs.
func DiscoverEntries(p *load.Program) []model.Endpoint {
	var eps []model.Endpoint
	schedules := typeSchedules(p)
	consumers, wrappers, impl := wrapperConsumers(p, set.Consumers)
	eachCallIn(p, func(pkg *load.Package, encl *load.FuncNode, call *ast.CallExpr, fn *types.Func) {
		path, recv, name := fn.Pkg().Path(), recvName(fn), fn.Name()
		for _, r := range consumers {
			if !wrappers[call] && matches(r, fn, impl) {
				eps = append(eps, consumer(p, pkg, encl, call, r)...)
			}
		}
		for _, r := range set.Jobs {
			if r.Pkg == path && r.Recv == recv && r.Name == name {
				eps = append(eps, job(p, pkg, call, r, schedules)...)
			}
		}
	})
	return eps
}

// eachCallIn visits every call to a known func in the module, with its enclosing func decl (nil outside funcs).
func eachCallIn(p *load.Program, visit func(pkg *load.Package, encl *load.FuncNode, call *ast.CallExpr, fn *types.Func)) {
	for _, pkg := range p.Pkgs {
		for _, f := range pkg.Files {
			for _, d := range f.Decls {
				var encl *load.FuncNode
				if fd, ok := d.(*ast.FuncDecl); ok {
					if obj, ok := pkg.Info.Defs[fd.Name].(*types.Func); ok {
						encl = p.FuncOf(obj)
					}
				}
				ast.Inspect(d, func(n ast.Node) bool {
					if call, ok := n.(*ast.CallExpr); ok {
						if fn, _ := Callee(pkg.Info, call); fn != nil && fn.Pkg() != nil {
							visit(pkg, encl, call, fn)
						}
					}
					return true
				})
			}
		}
	}
}

// wrapperConsumers adds a rule for each module func that passes its own handler param to a
// consumer call (directly or inside a closure), so wrappers like bus.QueueSubscribe(subject,
// queue, fn) count as consumer calls, also through any interface their type satisfies.
// It returns the rules, the wrapper call sites (not reported themselves) and each method
// rule's receiver type.
func wrapperConsumers(p *load.Program, base []ConsumerRule) ([]ConsumerRule, map[*ast.CallExpr]bool, map[ConsumerRule]types.Type) {
	all := append([]ConsumerRule{}, base...)
	seen := map[ConsumerRule]bool{}
	for _, r := range all {
		seen[r] = true
	}
	skip := map[*ast.CallExpr]bool{}
	impl := map[ConsumerRule]types.Type{}
	for range 4 {
		added := false
		rs := all
		eachCallIn(p, func(pkg *load.Package, encl *load.FuncNode, call *ast.CallExpr, fn *types.Func) {
			if encl == nil || skip[call] {
				return
			}
			for _, r := range rs {
				if !matches(r, fn, impl) {
					continue
				}
				w, ok := lift(pkg, encl, call, r)
				if !ok {
					continue
				}
				skip[call] = true
				if !seen[w] {
					seen[w], added = true, true
					all = append(all, w)
					if recv := encl.Sig.Recv(); recv != nil {
						impl[w] = recv.Type()
						if _, ptr := recv.Type().(*types.Pointer); !ptr {
							impl[w] = types.NewPointer(recv.Type())
						}
					}
				}
			}
		})
		if !added {
			break
		}
	}
	return all, skip, impl
}

// matches reports whether fn is the call r describes, or an interface method (named or
// literal interface) that r's wrapper type implements.
func matches(r ConsumerRule, fn *types.Func, impl map[ConsumerRule]types.Type) bool {
	if r.Name != fn.Name() {
		return false
	}
	if r.Pkg == fn.Pkg().Path() && r.Recv == recvName(fn) {
		return true
	}
	t, sig := impl[r], fn.Type().(*types.Signature)
	if t == nil || sig.Recv() == nil {
		return false
	}
	it, ok := sig.Recv().Type().Underlying().(*types.Interface)
	return ok && types.Implements(t, it)
}

// lift returns the rule for encl when encl only forwards a consumer call made with rule r.
func lift(pkg *load.Package, encl *load.FuncNode, call *ast.CallExpr, r ConsumerRule) (ConsumerRule, bool) {
	sig := encl.Sig
	w := ConsumerRule{Pkg: encl.Obj.Pkg().Path(), Recv: recvName(encl.Obj), Name: encl.Obj.Name(), System: r.System,
		Topics: paramIndex(pkg, sig, arg(call, r.Topics)), Group: paramIndex(pkg, sig, arg(call, r.Group)), Handler: -1}
	if r.Handler < 0 {
		// ponytail: a pull consumer (handler = enclosing func) moves up to its caller while it
		// returns a slice of messages; a loop that handles them returns no slice and stays.
		return w, returnsSlice(sig)
	}
	h := arg(call, r.Handler)
	if i := paramIndex(pkg, sig, h); i >= 0 {
		w.Handler = i
		return w, true
	}
	if lit, ok := ast.Unparen(h).(*ast.FuncLit); ok {
		if i := calledParam(pkg, sig, lit); i >= 0 {
			w.Handler = i
			return w, true
		}
	}
	return w, false
}

func paramIndex(pkg *load.Package, sig *types.Signature, e ast.Expr) int {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if e == nil || !ok {
		return -1
	}
	v, _ := pkg.Info.Uses[id].(*types.Var)
	for i := 0; v != nil && i < sig.Params().Len(); i++ {
		if sig.Params().At(i) == v {
			return i
		}
	}
	return -1
}

// calledParam returns the index of a func param of sig that lit calls: func(m *nats.Msg) { fn(m.Data) }.
func calledParam(pkg *load.Package, sig *types.Signature, lit *ast.FuncLit) int {
	out := -1
	ast.Inspect(lit.Body, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok && out < 0 {
			out = paramIndex(pkg, sig, c.Fun)
		}
		return out < 0
	})
	return out
}

func returnsSlice(sig *types.Signature) bool {
	for v := range sig.Results().Variables() {
		if _, ok := v.Type().Underlying().(*types.Slice); ok {
			return true
		}
	}
	return false
}

func arg(call *ast.CallExpr, i int) ast.Expr {
	if i < 0 || i >= len(call.Args) {
		return nil
	}
	return call.Args[i]
}

func consumer(p *load.Program, pkg *load.Package, encl *load.FuncNode, call *ast.CallExpr, r ConsumerRule) []model.Endpoint {
	var h ast.Expr
	if r.Handler >= 0 {
		if h = arg(call, r.Handler); h == nil {
			return nil
		}
	} else if encl == nil {
		return nil
	}
	ep := model.Endpoint{
		Kind: "consumer", Router: r.System, Method: "SUB",
		Registered: p.RelPos(call.Pos()), Middleware: []string{},
		Topics: Strings(p, pkg, arg(call, r.Topics)),
	}
	if g := Strings(p, pkg, arg(call, r.Group)); len(g) > 0 {
		ep.Group = g[0]
	}
	if h == nil { // pull consumer: the func that fetches handles the messages
		ep.Handler, ep.Func = shortFunc(encl.ID), encl.ID
	} else {
		ep.Handler = types.ExprString(h)
		if ep.Func = handlerFunc(p, pkg, h, r.Method); ep.Func == "" {
			p.Warn(h.Pos(), "unresolved consumer handler %s", ep.Handler)
		} else if _, lit := ast.Unparen(h).(*ast.FuncLit); lit {
			ep.Handler = shortFunc(ep.Func)
		}
	}
	topic := arg(call, r.Topics)
	switch _, lit := ast.Unparen(h).(*ast.FuncLit); {
	case ep.Group != "":
		ep.Path = ep.Group
	case len(ep.Topics) > 0:
		ep.Path = strings.Join(ep.Topics, ",")
	case topic != nil:
		ep.Path = types.ExprString(topic)
		p.Warn(topic.Pos(), "non-constant topic %s", ep.Path)
	case (h == nil || lit) && encl != nil:
		ep.Path = shortFunc(encl.ID)
	default:
		ep.Path = ep.Handler
	}
	return []model.Endpoint{ep}
}

// handlerFunc resolves a handler expression, looking through an interface-typed receiver
// (h.Handle, h from a constructor returning an interface) to the concrete method.
func handlerFunc(p *load.Program, pkg *load.Package, h ast.Expr, method string) model.FuncID {
	if method == "" {
		if res, ok := ResolveHandler(p, pkg, h); ok {
			return res.Func
		}
		sel, ok := ast.Unparen(h).(*ast.SelectorExpr)
		if !ok {
			return ""
		}
		h, method = sel.X, sel.Sel.Name
	}
	t := concreteType(p, pkg, h, 0)
	if t == nil {
		return ""
	}
	obj, _, _ := types.LookupFieldOrMethod(t, true, nil, method)
	if fn, ok := obj.(*types.Func); ok && p.FuncOf(fn) != nil {
		return load.FuncIDOf(fn)
	}
	return ""
}

func job(p *load.Program, pkg *load.Package, call *ast.CallExpr, r JobRule, schedules map[*types.TypeName][]string) []model.Endpoint {
	task := arg(call, r.Task)
	if task == nil {
		return nil
	}
	// A wrapper like gocron.NewTask(fn, args...) holds the func as its first arg.
	if tc, ok := ast.Unparen(task).(*ast.CallExpr); ok && r.Wrap != "" {
		if fn, _ := Callee(pkg.Info, tc); fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == r.Pkg && fn.Name() == r.Wrap && len(tc.Args) > 0 {
			task = tc.Args[0]
		}
	}
	base := model.Endpoint{Kind: "job", Router: r.Router, Method: "JOB", Handler: types.ExprString(task), Registered: p.RelPos(call.Pos()), Middleware: []string{}}
	if s := schedule(p, pkg, arg(call, r.Def)); s != "" {
		base.Schedule = []string{s}
	}
	// t.Run on an interface value: one job per implementation in the module.
	if sel, ok := ast.Unparen(task).(*ast.SelectorExpr); ok && r.Method == "" {
		if t := pkg.Info.TypeOf(sel.X); t != nil && types.IsInterface(t) && types.IsInterface(concreteType(p, pkg, sel.X, 0)) {
			iface := t.Underlying().(*types.Interface)
			var eps []model.Endpoint
			for _, tn := range moduleTypes(p) {
				if !types.Implements(types.NewPointer(tn.Type()), iface) {
					continue
				}
				obj, _, _ := types.LookupFieldOrMethod(types.NewPointer(tn.Type()), true, nil, sel.Sel.Name)
				fn, ok := obj.(*types.Func)
				if !ok || p.FuncOf(fn) == nil {
					continue
				}
				ep := base
				ep.Func = load.FuncIDOf(fn)
				ep.Path = lastSeg(tn.Pkg().Path()) + "." + tn.Name()
				ep.Schedule = schedules[tn]
				if len(ep.Schedule) == 0 {
					ep.Schedule = base.Schedule
				}
				eps = append(eps, ep)
			}
			return eps
		}
	}
	base.Func = handlerFunc(p, pkg, task, r.Method)
	if base.Func == "" {
		p.Warn(task.Pos(), "unresolved job func %s", base.Handler)
		base.Path = base.Handler
	} else {
		base.Path = shortFunc(base.Func)
	}
	return []model.Endpoint{base}
}

// typeSchedules maps each concrete type to the schedules passed to calls that build it:
// report.NewWorker(params, gocron.CronJob(cfg.Cron, true)) returns *report.worker.
func typeSchedules(p *load.Program) map[*types.TypeName][]string {
	out := map[*types.TypeName][]string{}
	for _, pkg := range p.Pkgs {
		for _, f := range pkg.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				for _, a := range call.Args {
					s := schedule(p, pkg, a)
					if s == "" {
						continue
					}
					t := concreteType(p, pkg, call, 0)
					if ptr, ok := t.(*types.Pointer); ok {
						t = ptr.Elem()
					}
					if named, ok := t.(*types.Named); ok && p.InModule(named.Obj().Pkg()) {
						tn := named.Obj()
						if !containsStr(out[tn], s) {
							out[tn] = append(out[tn], s)
						}
					}
				}
				return true
			})
		}
	}
	return out
}

// schedule describes a cron spec argument or a schedule built by a plugin library call.
func schedule(p *load.Program, pkg *load.Package, e ast.Expr) string {
	if e == nil {
		return ""
	}
	if s := Strings(p, pkg, e); len(s) == 1 { // a bare cron spec string
		if t := pkg.Info.TypeOf(e); t != nil && types.Identical(t.Underlying(), types.Typ[types.String]) {
			return "cron " + s[0]
		}
	}
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return ""
	}
	fn, _ := Callee(pkg.Info, call)
	if fn == nil || fn.Pkg() == nil {
		return ""
	}
	for _, pl := range set.Plugins {
		if pl.Schedule == nil {
			continue
		}
		if s := pl.Schedule(analyzer{p}, pkg, fn, call); s != "" {
			return s
		}
	}
	return ""
}

// Strings resolves e to string values: a constant, a []string literal, a local assigned
// from one, or a struct field's default tag (envconfig `default`, caarlos0/env `envDefault`).
func Strings(p *load.Program, pkg *load.Package, e ast.Expr) []string {
	return stringsOf(p, pkg, e, 0)
}

func stringsOf(p *load.Program, pkg *load.Package, e ast.Expr, depth int) []string {
	if e == nil || depth > 4 {
		return nil
	}
	e = ast.Unparen(e)
	if tv, ok := pkg.Info.Types[e]; ok && tv.Value != nil && tv.Value.Kind() == constant.String {
		return []string{constant.StringVal(tv.Value)}
	}
	switch x := e.(type) {
	case *ast.CompositeLit:
		var out []string
		for _, el := range x.Elts {
			out = append(out, stringsOf(p, pkg, el, depth+1)...)
		}
		return out
	case *ast.SelectorExpr:
		if sel, ok := pkg.Info.Selections[x]; ok && sel.Kind() == types.FieldVal {
			if tag := fieldTag(sel); tag != "" {
				st := reflect.StructTag(tag)
				for _, k := range []string{"default", "envDefault"} {
					if v, ok := st.Lookup(k); ok && v != "" {
						return splitList(v)
					}
				}
			}
		}
	case *ast.Ident:
		if v, ok := pkg.Info.Uses[x].(*types.Var); ok {
			for _, f := range pkg.Files {
				var rhs ast.Expr
				ast.Inspect(f, func(n ast.Node) bool {
					if as, ok := n.(*ast.AssignStmt); ok && rhs == nil && len(as.Lhs) == len(as.Rhs) {
						for i, l := range as.Lhs {
							if id, ok := l.(*ast.Ident); ok && pkg.Info.Defs[id] == v {
								rhs = as.Rhs[i]
							}
						}
					}
					return rhs == nil
				})
				if rhs != nil {
					return stringsOf(p, pkg, rhs, depth+1)
				}
			}
		}
	}
	return nil
}

func fieldTag(sel *types.Selection) string {
	t := sel.Recv()
	for {
		if ptr, ok := t.(*types.Pointer); ok {
			t = ptr.Elem()
			continue
		}
		break
	}
	st, ok := t.Underlying().(*types.Struct)
	if !ok {
		return ""
	}
	for i := 0; i < st.NumFields(); i++ {
		if st.Field(i) == sel.Obj() {
			return st.Tag(i)
		}
	}
	return ""
}

func splitList(v string) []string {
	var out []string
	for s := range strings.SplitSeq(v, ",") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// moduleTypes lists the named non-interface types declared in the module, sorted by name.
func moduleTypes(p *load.Program) []*types.TypeName {
	var out []*types.TypeName
	for _, pkg := range p.Pkgs {
		scope := pkg.Types.Scope()
		for _, name := range scope.Names() {
			if tn, ok := scope.Lookup(name).(*types.TypeName); ok && !tn.IsAlias() && !types.IsInterface(tn.Type()) {
				out = append(out, tn)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Pkg().Path()+"."+out[i].Name() < out[j].Pkg().Path()+"."+out[j].Name()
	})
	return out
}

func lastSeg(path string) string { return path[strings.LastIndexByte(path, '/')+1:] }

// shortFunc turns "a/b/pkg.(*T).M" into "pkg.T.M".
func shortFunc(id model.FuncID) string {
	s := lastSeg(string(id))
	return strings.NewReplacer("(*", "", ")", "").Replace(s)
}

func containsStr(xs []string, s string) bool {
	return slices.Contains(xs, s)
}
