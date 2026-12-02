package routes

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strings"

	"routeflow/internal/load"
)

// Reg is one route registration call.
type Reg struct {
	Rule    Rule
	Call    *ast.CallExpr
	Pkg     *load.Package
	Recv    ast.Expr // receiver expr, nil for package funcs
	Verb    string
	Path    string
	Handler ast.Expr
	RouteMW []ast.Expr
}

// Callee returns the static func called by call and the receiver expression for method calls.
func Callee(info *types.Info, call *ast.CallExpr) (*types.Func, ast.Expr) {
	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		fn, _ := info.Uses[fun].(*types.Func)
		return fn, nil
	case *ast.SelectorExpr:
		fn, _ := info.Uses[fun.Sel].(*types.Func)
		if sel, ok := info.Selections[fun]; ok && sel.Kind() == types.MethodVal {
			return fn, fun.X
		}
		return fn, nil
	case *ast.IndexExpr: // generic instantiation f[T](...)
		if id, ok := fun.X.(*ast.Ident); ok {
			fn, _ := info.Uses[id].(*types.Func)
			return fn, nil
		}
	}
	return nil, nil
}

// ConstString returns the constant string value of e.
func ConstString(info *types.Info, e ast.Expr) (string, bool) {
	tv, ok := info.Types[e]
	if !ok || tv.Value == nil || tv.Value.Kind() != constant.String {
		return "", false
	}
	return constant.StringVal(tv.Value), true
}

// IsHandlerType reports whether t is func-typed or has a ServeHTTP method.
func IsHandlerType(t types.Type) bool {
	if t == nil {
		return false
	}
	if _, ok := t.Underlying().(*types.Signature); ok {
		return true
	}
	return hasServeHTTP(t)
}

func hasServeHTTP(t types.Type) bool {
	ms := types.NewMethodSet(t)
	if _, ok := t.Underlying().(*types.Interface); !ok {
		if _, ok := t.(*types.Pointer); !ok {
			ms = types.NewMethodSet(types.NewPointer(t))
		}
	}
	return ms.Lookup(nil, "ServeHTTP") != nil
}

// Discover returns every route registration in the main module, in source order.
func Discover(p *load.Program) []Reg {
	var regs []Reg
	// gorilla: r.HandleFunc(...).Methods("GET", "POST"); the outer call is visited first.
	verbs := map[*ast.CallExpr][]string{}
	for _, pkg := range p.Pkgs {
		for _, f := range pkg.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				fn, recv := Callee(pkg.Info, call)
				if inner, vs, ok := methodsChain(pkg.Info, fn, recv, call); ok {
					verbs[inner] = vs
					return true
				}
				rule, ok := Match(fn)
				if !ok {
					return true
				}
				reg, ok := buildReg(p, pkg, call, recv, rule)
				if !ok {
					return true
				}
				if vs := verbs[call]; len(vs) > 0 {
					for _, v := range vs {
						reg.Verb = v
						regs = append(regs, reg)
					}
					return true
				}
				regs = append(regs, reg)
				return true
			})
		}
	}
	return regs
}

// methodsChain matches X.Methods("GET", ...) on a gorilla route made by call X; it returns X and the constant verbs.
func methodsChain(info *types.Info, fn *types.Func, recv ast.Expr, call *ast.CallExpr) (*ast.CallExpr, []string, bool) {
	if fn == nil || pkgPath(fn) != muxPkg || recvName(fn) != "Route" || fn.Name() != "Methods" {
		return nil, nil, false
	}
	inner, ok := ast.Unparen(recv).(*ast.CallExpr)
	if !ok {
		return nil, nil, false
	}
	var vs []string
	for _, a := range call.Args {
		if v, ok := ConstString(info, a); ok {
			vs = append(vs, strings.ToUpper(v))
		}
	}
	return inner, vs, true
}

func argAt(args []ast.Expr, i int) ast.Expr {
	if i < 0 {
		i = len(args) + i
	}
	if i < 0 || i >= len(args) {
		return nil
	}
	return args[i]
}

func buildReg(p *load.Program, pkg *load.Package, call *ast.CallExpr, recv ast.Expr, rule Rule) (Reg, bool) {
	pathExpr := argAt(call.Args, rule.PathArg)
	hExpr := argAt(call.Args, rule.HandlerArg)
	if pathExpr == nil || hExpr == nil {
		return Reg{}, false
	}
	path, ok := ConstString(pkg.Info, pathExpr)
	if !ok {
		p.Warn(call.Pos(), "skip route: non-constant path %s", types.ExprString(pathExpr))
		return Reg{}, false
	}
	if !IsHandlerType(pkg.Info.TypeOf(hExpr)) || isStripPrefix(pkg.Info, hExpr) {
		return Reg{}, false // mounts are handled by Propagate, not as endpoints
	}
	verb := rule.Verb
	if rule.MethodArg >= 0 {
		v, ok := ConstString(pkg.Info, argAt(call.Args, rule.MethodArg))
		if !ok {
			p.Warn(call.Pos(), "skip route: non-constant method")
			return Reg{}, false
		}
		verb = strings.ToUpper(v)
	}
	if rule.Pattern {
		if i := strings.IndexByte(path, ' '); i > 0 {
			verb, path = path[:i], strings.TrimLeft(path[i+1:], " ")
		} else {
			verb = "ANY"
		}
	}
	reg := Reg{Rule: rule, Call: call, Pkg: pkg, Recv: recv, Verb: verb, Path: path, Handler: hExpr}
	// Middleware is every arg after the path except the handler:
	// before it in gin style, after it in echo style.
	hi := rule.HandlerArg
	if hi < 0 {
		hi += len(call.Args)
	}
	for i := rule.PathArg + 1; i < len(call.Args); i++ {
		if i != hi {
			reg.RouteMW = append(reg.RouteMW, call.Args[i])
		}
	}
	return reg, true
}

func isStripPrefix(info *types.Info, e ast.Expr) bool {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return false
	}
	fn, _ := Callee(info, call)
	return fn != nil && pkgPath(fn) == httpPkg && fn.Name() == "StripPrefix"
}
