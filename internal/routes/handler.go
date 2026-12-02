package routes

import (
	"go/ast"
	"go/constant"
	"go/types"

	"routeflow/internal/load"
	"routeflow/internal/model"
)

// Resolved is the func that really handles an endpoint.
type Resolved struct {
	Func    model.FuncID
	Factory model.FuncID
	Bound   []model.Binding
}

const maxFactoryDepth = 3

// ResolveHandler finds the func behind a handler expression (spec §3.3).
func ResolveHandler(p *load.Program, pkg *load.Package, e ast.Expr) (Resolved, bool) {
	return resolve(p, pkg, e, 0)
}

func resolve(p *load.Program, pkg *load.Package, e ast.Expr, depth int) (Resolved, bool) {
	info := pkg.Info
	e = ast.Unparen(e)
	switch x := e.(type) {
	case *ast.FuncLit:
		if n := p.LitNode(x); n != nil {
			return Resolved{Func: n.ID}, true
		}
	case *ast.Ident, *ast.SelectorExpr:
		var id *ast.Ident
		if s, ok := x.(*ast.SelectorExpr); ok {
			id = s.Sel
		} else {
			id = x.(*ast.Ident)
		}
		if fn, ok := info.Uses[id].(*types.Func); ok {
			if p.FuncOf(fn) != nil {
				return Resolved{Func: load.FuncIDOf(fn)}, true
			}
			return Resolved{}, false
		}
	case *ast.UnaryExpr:
		return resolve(p, pkg, x.X, depth)
	case *ast.CallExpr:
		if tv, ok := info.Types[x.Fun]; ok && tv.IsType() && len(x.Args) == 1 {
			return resolve(p, pkg, x.Args[0], depth) // http.HandlerFunc(f)
		}
		fn, _ := Callee(info, x)
		if node := p.FuncOf(fn); node != nil && depth < maxFactoryDepth {
			if r, ok := resolveFactory(p, pkg, node, x, depth); ok {
				return r, true
			}
		} else if node == nil {
			for _, a := range x.Args { // wrapper: otelhttp.NewHandler(h, "op")
				if r, ok := resolve(p, pkg, a, depth); ok {
					return r, true
				}
			}
		}
	}
	if t := info.TypeOf(e); t != nil && hasServeHTTP(t) {
		if id, ok := serveHTTPOf(p, t); ok {
			return Resolved{Func: id}, true
		}
	}
	return Resolved{}, false
}

func serveHTTPOf(p *load.Program, t types.Type) (model.FuncID, bool) {
	if _, ok := t.Underlying().(*types.Interface); ok {
		return "", false
	}
	if _, ok := t.(*types.Pointer); !ok {
		t = types.NewPointer(t)
	}
	obj, _, _ := types.LookupFieldOrMethod(t, true, nil, "ServeHTTP")
	fn, ok := obj.(*types.Func)
	if !ok || p.FuncOf(fn) == nil {
		return "", false
	}
	return load.FuncIDOf(fn), true
}

// resolveFactory follows a module func that returns a handler: the first return expr that resolves wins.
func resolveFactory(p *load.Program, callerPkg *load.Package, node *load.FuncNode, call *ast.CallExpr, depth int) (Resolved, bool) {
	body := node.Body()
	if body == nil {
		return Resolved{}, false
	}
	var found Resolved
	ok := false
	ast.Inspect(body, func(n ast.Node) bool {
		if ok {
			return false
		}
		if _, isLit := n.(*ast.FuncLit); isLit {
			return false // returns inside nested literals belong to them
		}
		ret, isRet := n.(*ast.ReturnStmt)
		if !isRet || len(ret.Results) != 1 {
			return true
		}
		if r, rok := resolve(p, node.Pkg, ret.Results[0], depth+1); rok {
			found, ok = r, true
		}
		return true
	})
	if !ok {
		return Resolved{}, false
	}
	if found.Factory == "" {
		found.Factory = node.ID
		found.Bound = bindArgs(p, callerPkg, call)
	}
	return found, true
}

// bindArgs records call-site args that are funcs or constants.
func bindArgs(p *load.Program, callerPkg *load.Package, call *ast.CallExpr) []model.Binding {
	var out []model.Binding
	info := callerPkg.Info
	for i, a := range call.Args {
		if tv, ok := info.Types[a]; ok && tv.Value != nil {
			out = append(out, model.Binding{Param: i, Const: constText(tv.Value)})
			continue
		}
		if isFuncTyped(info.TypeOf(a)) {
			if r, ok := resolve(p, callerPkg, a, maxFactoryDepth); ok {
				out = append(out, model.Binding{Param: i, Func: r.Func})
			}
		}
	}
	return out
}

func isFuncTyped(t types.Type) bool {
	if t == nil {
		return false
	}
	_, ok := t.Underlying().(*types.Signature)
	return ok
}

func constText(v constant.Value) string {
	if v.Kind() == constant.String {
		return constant.StringVal(v)
	}
	return v.ExactString()
}
