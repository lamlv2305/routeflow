package routes

import (
	"go/ast"
	"go/types"

	"routeflow/internal/load"
	"routeflow/internal/model"
)

// Endpoints turns registrations into endpoints, one per router value the receiver may hold.
func Endpoints(p *load.Program, st *State, regs []Reg) []model.Endpoint {
	var eps []model.Endpoint
	for _, reg := range regs {
		rs := []Router{{}}
		if reg.Recv != nil {
			if got := st.Of(reg.Pkg, reg.Recv); len(got) > 0 {
				rs = got
			} else {
				p.Warn(reg.Call.Pos(), "unknown router %s", types.ExprString(reg.Recv))
			}
		}
		for _, r := range rs {
			ep := model.Endpoint{
				Kind:       "http",
				Router:     reg.Rule.Router,
				Method:     reg.Verb,
				Path:       JoinPath(r.Prefix, reg.Path),
				Handler:    types.ExprString(reg.Handler),
				Registered: p.RelPos(reg.Call.Pos()),
				Middleware: exprTexts(concat(r.MW, reg.RouteMW)),
			}
			if res, ok := ResolveHandler(p, reg.Pkg, reg.Handler); ok {
				ep.Func, ep.Factory, ep.Bound = res.Func, res.Factory, res.Bound
			} else {
				p.Warn(reg.Handler.Pos(), "unresolved handler %s", ep.Handler)
			}
			ep.CRUD, ep.Resource = model.CRUD(ep.Method, ep.Path)
			eps = append(eps, ep)
		}
	}
	eps = append(eps, DiscoverRPC(p)...)
	eps = append(eps, DiscoverEntries(p)...)
	model.AssignIDs(eps)
	return eps
}

func exprTexts(es []ast.Expr) []string {
	out := []string{}
	for _, e := range es {
		out = append(out, types.ExprString(e))
	}
	return out
}
