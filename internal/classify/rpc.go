package classify

import (
	"go/ast"
	"go/types"
	"strings"

	"routeflow/internal/rules"
)

// rpcCode matches an error-code builder from the plugins (status.Error(codes.X, …),
// connect.NewError(connect.CodeX, …)) and returns the code name ("NotFound");
// the name is "" when arg 0 is not a selector.
func rpcCode(codes []rules.ErrCode, callee *types.Func, call *ast.CallExpr) (string, bool) {
	path, name := pkgPath(callee), callee.Name()
	for _, r := range codes {
		if r.Pkg != path || !contains(r.Names, name) {
			continue
		}
		if len(call.Args) == 0 {
			return "", true
		}
		sel, ok := ast.Unparen(call.Args[0]).(*ast.SelectorExpr)
		if !ok {
			return "", true
		}
		return strings.TrimPrefix(sel.Sel.Name, r.Trim), true
	}
	return "", false
}
