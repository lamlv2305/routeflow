// Package chi teaches routeflow the chi router (github.com/go-chi/chi/v5).
package chi

import (
	"strings"

	"routeflow/internal/rules"
)

const pkg = "github.com/go-chi/chi/v5"

var Plugin = rules.Plugin{
	Name: pkg, Tested: true,
	Routes: func() []rules.Route {
		var rs []rules.Route
		for _, recv := range []string{"Mux", "Router"} {
			for _, n := range []string{"Get", "Post", "Put", "Delete", "Patch", "Head", "Options"} {
				rs = append(rs, rules.Route{Router: "chi", Pkg: pkg, Recv: recv, Name: n, Verb: strings.ToUpper(n), MethodArg: -1, PathArg: 0, HandlerArg: 1})
			}
			rs = append(rs,
				rules.Route{Router: "chi", Pkg: pkg, Recv: recv, Name: "Method", MethodArg: 0, PathArg: 1, HandlerArg: 2},
				rules.Route{Router: "chi", Pkg: pkg, Recv: recv, Name: "Handle", Verb: "ANY", MethodArg: -1, PathArg: 0, HandlerArg: 1},
				rules.Route{Router: "chi", Pkg: pkg, Recv: recv, Name: "HandleFunc", Verb: "ANY", MethodArg: -1, PathArg: 0, HandlerArg: 1},
			)
		}
		return rs
	}(),
	Groups: []rules.Group{
		{Pkg: pkg, Recv: "Mux", Name: "Route", PrefixArg: 0, MWFrom: -1, FuncArg: 1},
		{Pkg: pkg, Recv: "Router", Name: "Route", PrefixArg: 0, MWFrom: -1, FuncArg: 1},
		{Pkg: pkg, Recv: "Mux", Name: "Group", PrefixArg: -1, MWFrom: -1, FuncArg: 0},
		{Pkg: pkg, Recv: "Router", Name: "Group", PrefixArg: -1, MWFrom: -1, FuncArg: 0},
		{Pkg: pkg, Recv: "Mux", Name: "With", PrefixArg: -1, MWFrom: 0, FuncArg: -1},
		{Pkg: pkg, Recv: "Router", Name: "With", PrefixArg: -1, MWFrom: 0, FuncArg: -1},
	},
	Mounts: []rules.Mount{
		{Pkg: pkg, Recv: "Mux", Name: "Mount", PrefixArg: 0, SubArg: 1},
		{Pkg: pkg, Recv: "Router", Name: "Mount", PrefixArg: 0, SubArg: 1},
	},
	Ctors:    []rules.Ctor{{Pkg: pkg, Name: "NewRouter"}, {Pkg: pkg, Name: "NewMux"}},
	Uses:     []rules.Use{{Pkg: pkg, Recv: "Mux", Name: "Use"}, {Pkg: pkg, Recv: "Router", Name: "Use"}},
	Contexts: []rules.Context{{Pkg: pkg, Input: []string{"URLParam"}}},
}
