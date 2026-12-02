// Package echo teaches routeflow the echo router (github.com/labstack/echo/v4).
package echo

import "routeflow/internal/rules"

const pkg = "github.com/labstack/echo/v4"

var Plugin = rules.Plugin{
	Name: pkg, Tested: true,
	Routes: func() []rules.Route {
		var rs []rules.Route
		for _, recv := range []string{"Echo", "Group"} {
			for _, v := range []string{"GET", "POST", "PUT", "DELETE", "PATCH", "HEAD", "OPTIONS"} {
				rs = append(rs, rules.Route{Router: "echo", Pkg: pkg, Recv: recv, Name: v, Verb: v, MethodArg: -1, PathArg: 0, HandlerArg: 1})
			}
			rs = append(rs, rules.Route{Router: "echo", Pkg: pkg, Recv: recv, Name: "Add", MethodArg: 0, PathArg: 1, HandlerArg: 2})
		}
		return rs
	}(),
	Groups: []rules.Group{
		{Pkg: pkg, Recv: "Echo", Name: "Group", PrefixArg: 0, MWFrom: 1, FuncArg: -1},
		{Pkg: pkg, Recv: "Group", Name: "Group", PrefixArg: 0, MWFrom: 1, FuncArg: -1},
	},
	Ctors: []rules.Ctor{{Pkg: pkg, Name: "New"}},
	Uses:  []rules.Use{{Pkg: pkg, Recv: "Echo", Name: "Use"}, {Pkg: pkg, Recv: "Group", Name: "Use"}},
	Contexts: []rules.Context{{Pkg: pkg, Recv: "Context",
		Input:    []string{"Bind", "Param", "QueryParam", "FormValue"},
		Response: []string{"JSON", "String", "NoContent", "Blob"}}},
}
