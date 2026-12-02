package classify

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strings"

	"routeflow/internal/load"
	"routeflow/internal/model"
	"routeflow/internal/routes"
)

func topicName(name string) bool {
	n := strings.ToLower(name)
	return strings.Contains(n, "topic") || strings.Contains(n, "subj")
}

// publishTopic finds the topic of a publish call: a constant, a param of the
// enclosing func (resolved later per call path), or the Topic field of a value
// built in this func, e.g. e := event.New(TopicX, p); producer.Produce(e.Topic, ...).
func (c *Classifier) publishTopic(pkg *load.Package, fn *load.FuncNode, callee *types.Func, call *ast.CallExpr) (string, *model.ParamRef) {
	sig := callee.Type().(*types.Signature)
	var cands []int
	for i := 0; i < sig.Params().Len() && i < len(call.Args); i++ {
		if topicName(sig.Params().At(i).Name()) {
			cands = append(cands, i)
		}
	}
	if len(cands) == 0 {
		for i := 0; i < sig.Params().Len() && i < len(call.Args); i++ {
			t := sig.Params().At(i).Type()
			if b, ok := t.Underlying().(*types.Basic); ok && b.Kind() == types.String {
				cands = append(cands, i)
				break
			}
		}
	}
	if len(cands) == 0 { // the topic sits inside a message struct; ctx and other interfaces carry none
		for i, a := range call.Args {
			if t := pkg.Info.TypeOf(a); t == nil || !types.IsInterface(t) {
				cands = append(cands, i)
			}
		}
	}
	for _, i := range cands {
		if t, ref := c.topicOf(pkg, fn, call.Args[i], 0); t != "" || ref != nil {
			return t, ref
		}
	}
	return "", nil
}

func (c *Classifier) topicOf(pkg *load.Package, fn *load.FuncNode, e ast.Expr, depth int) (string, *model.ParamRef) {
	if depth > 8 || e == nil {
		return "", nil
	}
	e = ast.Unparen(e)
	if tv, ok := pkg.Info.Types[e]; ok && tv.Value != nil && tv.Value.Kind() == constant.String {
		return constant.StringVal(tv.Value), nil
	}
	switch x := e.(type) {
	case *ast.Ident:
		v, ok := pkg.Info.Uses[x].(*types.Var)
		if !ok {
			return "", nil
		}
		if ref, ok := c.params[v]; ok {
			r := ref
			return "", &r
		}
		return c.topicOf(pkg, fn, defOf(pkg, v), depth+1)
	case *ast.UnaryExpr:
		return c.topicOf(pkg, fn, x.X, depth+1)
	case *ast.StarExpr:
		return c.topicOf(pkg, fn, x.X, depth+1)
	case *ast.SelectorExpr:
		if topicName(x.Sel.Name) {
			return c.topicOf(pkg, fn, x.X, depth+1)
		}
	case *ast.CompositeLit:
		for _, el := range x.Elts {
			kv, ok := el.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			if k, ok := kv.Key.(*ast.Ident); ok && topicName(k.Name) {
				return c.topicOf(pkg, fn, kv.Value, depth+1)
			}
			if t, ref := c.topicOf(pkg, fn, kv.Value, depth+1); t != "" || ref != nil {
				return t, ref
			}
		}
	case *ast.CallExpr:
		return c.topicOfCall(pkg, fn, x, depth)
	}
	return "", nil
}

// topicOfCall handles a value built by a call: event.New(TopicX, p).Trace(id),
// or a module func that returns such a value.
func (c *Classifier) topicOfCall(pkg *load.Package, fn *load.FuncNode, call *ast.CallExpr, depth int) (string, *model.ParamRef) {
	if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
		if inner, ok := ast.Unparen(sel.X).(*ast.CallExpr); ok { // method chain
			if t, ref := c.topicOfCall(pkg, fn, inner, depth+1); t != "" || ref != nil {
				return t, ref
			}
		}
	}
	callee, _ := routes.Callee(pkg.Info, call)
	if callee == nil {
		return "", nil
	}
	sig := callee.Type().(*types.Signature)
	for i := 0; i < sig.Params().Len() && i < len(call.Args); i++ {
		if topicName(sig.Params().At(i).Name()) {
			return c.topicOf(pkg, fn, call.Args[i], depth+1)
		}
	}
	// A module func that returns a value with a Topic field: map its param back to our arg.
	node := c.p.FuncOf(callee)
	if node == nil || node.Body() == nil {
		return "", nil
	}
	var t string
	var ref *model.ParamRef
	ast.Inspect(node.Body(), func(n ast.Node) bool {
		if t != "" || ref != nil {
			return false
		}
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}
		ret, ok := n.(*ast.ReturnStmt)
		if !ok || len(ret.Results) == 0 {
			return true
		}
		t, ref = c.topicOf(node.Pkg, node, ret.Results[0], depth+1)
		if ref != nil && ref.Func == node.ID && ref.Index < len(call.Args) {
			t, ref = c.topicOf(pkg, fn, call.Args[ref.Index], depth+1)
		}
		return true
	})
	return t, ref
}

// defOf returns the expression first assigned to local v, searching the file that
// declares v so closures see vars captured from the outer func.
func defOf(pkg *load.Package, v *types.Var) ast.Expr {
	var file *ast.File
	for _, f := range pkg.Files {
		if f.FileStart <= v.Pos() && v.Pos() < f.FileEnd {
			file = f
		}
	}
	if file == nil {
		return nil
	}
	var rhs ast.Expr
	ast.Inspect(file, func(n ast.Node) bool {
		if rhs != nil {
			return false
		}
		switch s := n.(type) {
		case *ast.AssignStmt:
			if len(s.Lhs) != len(s.Rhs) {
				return true
			}
			for i, l := range s.Lhs {
				if id, ok := l.(*ast.Ident); ok && (pkg.Info.Defs[id] == v || pkg.Info.Uses[id] == v) {
					rhs = s.Rhs[i]
				}
			}
		case *ast.ValueSpec:
			for i, id := range s.Names {
				if pkg.Info.Defs[id] == v && i < len(s.Values) {
					rhs = s.Values[i]
				}
			}
		}
		return true
	})
	return rhs
}

// publishImpl returns the publish method of a library type implementing module interface
// iface (*kk.Producer behind a local producer port). Only mq publish sinks qualify.
func (c *Classifier) publishImpl(iface *types.Named, method string) *types.Func {
	key := iface.Obj().Pkg().Path() + "." + iface.Obj().Name() + "." + method
	if fn, ok := c.impls[key]; ok {
		return fn
	}
	c.impls[key] = nil
	it, ok := iface.Underlying().(*types.Interface)
	if !ok {
		return nil
	}
	seen := map[*types.Package]bool{}
	var found *types.Func
	var visit func(p *types.Package)
	visit = func(p *types.Package) {
		if found != nil || seen[p] {
			return
		}
		seen[p] = true
		if !c.p.InModule(p) {
			scope := p.Scope()
			for _, n := range scope.Names() {
				tn, ok := scope.Lookup(n).(*types.TypeName)
				if !ok || types.IsInterface(tn.Type()) {
					continue
				}
				ptr := types.NewPointer(tn.Type())
				if !types.Implements(ptr, it) {
					continue
				}
				obj, _, _ := types.LookupFieldOrMethod(ptr, true, p, method)
				if fn, ok := obj.(*types.Func); ok {
					if s, ok := MatchSink(c.sinks, fn); ok && s.IsPublish() {
						found = fn
						return
					}
				}
			}
		}
		for _, imp := range p.Imports() {
			visit(imp)
		}
	}
	visit(iface.Obj().Pkg())
	c.impls[key] = found
	return found
}
