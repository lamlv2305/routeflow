package routes

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strings"

	"routeflow/internal/load"
	"routeflow/internal/model"
)

// DiscoverRPC returns one endpoint per implemented RPC method registered with
// RegisterXServer(s, impl) (gRPC) or xconnect.NewXHandler(impl) (Connect).
// Methods the impl only gets from an embedded Unimplemented* type are skipped.
func DiscoverRPC(p *load.Program) []model.Endpoint {
	var eps []model.Endpoint
	for _, pkg := range p.Pkgs {
		for _, f := range pkg.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				fn, _ := Callee(pkg.Info, call)
				if fn == nil || p.FuncOf(fn) == nil {
					return true
				}
				if kind, iface, arg, ok := rpcRegistration(p, fn, call); ok {
					eps = append(eps, rpcEndpoints(p, pkg, call, fn, kind, iface, arg)...)
				}
				return true
			})
		}
	}
	return eps
}

// rpcRegistration matches a service registration from the plugins (gRPC Register*Server, Connect New*Handler)
// and returns the service interface and the impl arg.
func rpcRegistration(p *load.Program, fn *types.Func, call *ast.CallExpr) (string, *types.Named, ast.Expr, bool) {
	sig := fn.Type().(*types.Signature)
	if sig.Recv() != nil {
		return "", nil, nil, false
	}
	name := fn.Name()
	ifaceAt := func(i int, suffix string) (*types.Named, bool) {
		if i >= sig.Params().Len() || i >= len(call.Args) {
			return nil, false
		}
		n, ok := sig.Params().At(i).Type().(*types.Named)
		if !ok || !p.InModule(n.Obj().Pkg()) || !strings.HasSuffix(n.Obj().Name(), suffix) {
			return nil, false
		}
		_, isIface := n.Underlying().(*types.Interface)
		return n, isIface
	}
	for _, r := range set.RPCs {
		if !strings.HasPrefix(name, r.NamePrefix) || !strings.HasSuffix(name, r.NameSuffix) || !strings.HasSuffix(fn.Pkg().Path(), r.PkgSuffix) {
			continue
		}
		if n, ok := ifaceAt(r.IfaceArg, r.IfaceSuffix); ok {
			return r.Kind, n, call.Args[r.IfaceArg], true
		}
	}
	return "", nil, nil, false
}

func rpcEndpoints(p *load.Program, pkg *load.Package, call *ast.CallExpr, fn *types.Func, kind string, iface *types.Named, arg ast.Expr) []model.Endpoint {
	svc := strings.TrimSuffix(strings.TrimSuffix(iface.Obj().Name(), "Server"), "Handler")
	service := svc
	if kind == "grpc" {
		if s, ok := grpcServiceName(p, iface.Obj().Pkg().Path(), svc+"_ServiceDesc"); ok {
			service = s
		}
	}
	implT := concreteType(p, pkg, arg, 0)
	argText := types.ExprString(arg)
	it := iface.Underlying().(*types.Interface)
	var eps []model.Endpoint
	for m := range it.Methods() {
		if !m.Exported() {
			continue // mustEmbedUnimplemented…
		}
		path := "/" + service + "/" + m.Name()
		if kind == "connect" {
			if c, ok := fn.Pkg().Scope().Lookup(svc + m.Name() + "Procedure").(*types.Const); ok && c.Val().Kind() == constant.String {
				path = constant.StringVal(c.Val())
			}
		}
		ep := model.Endpoint{
			Kind:       kind,
			Router:     kind,
			Method:     "RPC",
			Path:       path,
			Handler:    argText + "." + m.Name(),
			Registered: p.RelPos(call.Pos()),
			Middleware: []string{},
		}
		if implT != nil {
			obj, _, _ := types.LookupFieldOrMethod(implT, true, nil, m.Name())
			if impl, ok := obj.(*types.Func); ok {
				if strings.HasPrefix(recvTypeName(impl), "Unimplemented") {
					continue // promoted from the embedded Unimplemented* type
				}
				if p.FuncOf(impl) != nil {
					ep.Func = load.FuncIDOf(impl)
				}
			}
		}
		if ep.Func == "" {
			p.Warn(arg.Pos(), "unresolved handler %s", ep.Handler)
		}
		ep.CRUD, ep.Resource = RPCCRUD(m.Name())
		eps = append(eps, ep)
	}
	return eps
}

func recvTypeName(fn *types.Func) string {
	recv := fn.Type().(*types.Signature).Recv()
	if recv == nil {
		return ""
	}
	t := recv.Type()
	if pt, ok := t.(*types.Pointer); ok {
		t = pt.Elem()
	}
	if n, ok := t.(*types.Named); ok {
		return n.Obj().Name()
	}
	return ""
}

// grpcServiceName reads ServiceName from the `var <name> = grpc.ServiceDesc{…}` literal in pkgPath.
func grpcServiceName(p *load.Program, pkgPath, name string) (string, bool) {
	pkg := p.ByPath[pkgPath]
	if pkg == nil {
		return "", false
	}
	for _, f := range pkg.Files {
		for _, d := range f.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, s := range gd.Specs {
				vs, ok := s.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for i, id := range vs.Names {
					if id.Name != name || i >= len(vs.Values) {
						continue
					}
					lit, ok := ast.Unparen(vs.Values[i]).(*ast.CompositeLit)
					if !ok {
						continue
					}
					for _, e := range lit.Elts {
						kv, ok := e.(*ast.KeyValueExpr)
						if !ok {
							continue
						}
						if k, isID := kv.Key.(*ast.Ident); isID && k.Name == "ServiceName" {
							return ConstString(pkg.Info, kv.Value)
						}
					}
				}
			}
		}
	}
	return "", false
}

var rpcVerbs = []struct {
	op       string
	prefixes []string
}{
	{"Create", []string{"Create", "Add", "Insert"}},
	{"Read", []string{"Get", "List", "Find", "Search"}},
	{"Update", []string{"Update", "Set", "Patch"}},
	{"Delete", []string{"Delete", "Remove"}},
}

// RPCCRUD maps an RPC name to a CRUD op by its verb prefix: GetUser → Read, "user".
func RPCCRUD(name string) (op, resource string) {
	for _, v := range rpcVerbs {
		for _, pre := range v.prefixes {
			if rest, ok := strings.CutPrefix(name, pre); ok && rest != "" {
				return v.op, strings.ToLower(rest)
			}
		}
	}
	return "", ""
}

// concreteType returns the static type of e, looking through interface-typed vars and
// constructors (`h := NewX(); Register(s, h)` where NewX returns the service interface)
// to the concrete type they hold.
func concreteType(p *load.Program, pkg *load.Package, e ast.Expr, depth int) types.Type {
	t := pkg.Info.TypeOf(e)
	if tup, ok := t.(*types.Tuple); ok && tup.Len() > 0 { // NewX() (T, error)
		t = tup.At(0).Type()
	}
	if t == nil || !types.IsInterface(t) || depth > 4 {
		return t
	}
	e = ast.Unparen(e)
	switch x := e.(type) {
	case *ast.Ident:
		obj := pkg.Info.Uses[x]
		if obj == nil {
			return t
		}
		var rhs ast.Expr
		for _, f := range pkg.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if as, ok := n.(*ast.AssignStmt); ok && rhs == nil && len(as.Lhs) == len(as.Rhs) {
					for i, l := range as.Lhs {
						if id, ok := l.(*ast.Ident); ok && (pkg.Info.Defs[id] == obj || pkg.Info.Uses[id] == obj) {
							rhs = as.Rhs[i]
						}
					}
				}
				return rhs == nil
			})
		}
		if rhs != nil {
			if ct := concreteType(p, pkg, rhs, depth+1); ct != nil && !types.IsInterface(ct) {
				return ct
			}
		}
	case *ast.CallExpr:
		fn, _ := Callee(pkg.Info, x)
		node := p.FuncOf(fn)
		if node == nil || node.Body() == nil {
			return t
		}
		var found types.Type
		ast.Inspect(node.Body(), func(n ast.Node) bool {
			if found != nil {
				return false
			}
			if _, ok := n.(*ast.FuncLit); ok {
				return false
			}
			if ret, ok := n.(*ast.ReturnStmt); ok && len(ret.Results) >= 1 {
				if ct := concreteType(p, node.Pkg, ret.Results[0], depth+1); ct != nil && !types.IsInterface(ct) && ct != types.Typ[types.UntypedNil] {
					found = ct
				}
			}
			return true
		})
		if found != nil {
			return found
		}
	}
	return t
}
