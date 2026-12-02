// Package connectrpc teaches routeflow Connect RPC (connectrpc.com/connect).
package connectrpc

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strings"

	"routeflow/internal/load"
	"routeflow/internal/model"
	"routeflow/internal/rules"
)

var Plugin = rules.Plugin{
	Name: "connectrpc.com/connect", Tested: true,
	Sinks: []rules.Sink{{Prefix: "connectrpc.com/connect", Kind: "rpc", System: "Connect", Methods: []string{"Call*"}, OnCall: procedure}},
	Codes: []rules.ErrCode{{Pkg: "connectrpc.com/connect", Names: []string{"NewError"}, Trim: "Code"}},
	RPCs:  []rules.RPCReg{{Kind: "connect", NamePrefix: "New", NameSuffix: "Handler", PkgSuffix: "connect", IfaceArg: 0, IfaceSuffix: "Handler"}},
}

// procedure names a generated client call by its procedure: c.getUser.CallUnary(ctx, req),
// where the client's getUser field was built with connect.NewClient(h, baseURL+XProcedure).
func procedure(pkg *load.Package, call *ast.CallExpr, s *model.Sink) {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return
	}
	field, ok := ast.Unparen(sel.X).(*ast.SelectorExpr)
	if !ok {
		return
	}
	obj, _ := pkg.Info.Uses[field.Sel].(*types.Var)
	if obj == nil || !obj.IsField() {
		return
	}
	for _, f := range pkg.Files {
		ast.Inspect(f, func(n ast.Node) bool {
			kv, ok := n.(*ast.KeyValueExpr)
			if !ok {
				return true
			}
			if k, ok := kv.Key.(*ast.Ident); !ok || pkg.Info.Uses[k] != obj {
				return true
			}
			if c, ok := ast.Unparen(kv.Value).(*ast.CallExpr); ok && len(c.Args) > 1 {
				if p := slashConst(pkg.Info, c.Args[1]); p != "" {
					s.Op = p
				}
			}
			return false
		})
	}
}

// slashConst finds a constant "/pkg.Svc/Method" in e, looking through string concatenation.
func slashConst(info *types.Info, e ast.Expr) string {
	if tv, ok := info.Types[e]; ok && tv.Value != nil && tv.Value.Kind() == constant.String {
		if v := constant.StringVal(tv.Value); strings.HasPrefix(v, "/") {
			return v
		}
	}
	if b, ok := ast.Unparen(e).(*ast.BinaryExpr); ok {
		if v := slashConst(info, b.Y); v != "" {
			return v
		}
		return slashConst(info, b.X)
	}
	return ""
}
