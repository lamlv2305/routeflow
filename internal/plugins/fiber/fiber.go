// Package fiber teaches routeflow the fiber router (github.com/gofiber/fiber/v2).
package fiber

import (
	"strings"

	"routeflow/internal/rules"
)

const pkg = "github.com/gofiber/fiber/v2"

var Plugin = rules.Plugin{
	Name: pkg, Tested: true,
	Routes: func() []rules.Route {
		var rs []rules.Route
		for _, recv := range []string{"App", "Group", "Router"} {
			for _, n := range []string{"Get", "Post", "Put", "Delete", "Patch", "Head", "Options"} {
				rs = append(rs, rules.Route{Router: "fiber", Pkg: pkg, Recv: recv, Name: n, Verb: strings.ToUpper(n), MethodArg: -1, PathArg: 0, HandlerArg: -1})
			}
			rs = append(rs, rules.Route{Router: "fiber", Pkg: pkg, Recv: recv, Name: "All", Verb: "ANY", MethodArg: -1, PathArg: 0, HandlerArg: -1})
		}
		return rs
	}(),
	Groups: []rules.Group{
		{Pkg: pkg, Recv: "App", Name: "Group", PrefixArg: 0, MWFrom: 1, FuncArg: -1},
		{Pkg: pkg, Recv: "Group", Name: "Group", PrefixArg: 0, MWFrom: 1, FuncArg: -1},
		{Pkg: pkg, Recv: "Router", Name: "Group", PrefixArg: 0, MWFrom: 1, FuncArg: -1},
	},
	Ctors: []rules.Ctor{{Pkg: pkg, Name: "New"}},
	Uses:  []rules.Use{{Pkg: pkg, Recv: "App", Name: "Use"}, {Pkg: pkg, Recv: "Group", Name: "Use"}, {Pkg: pkg, Recv: "Router", Name: "Use"}},
	Contexts: []rules.Context{{Pkg: pkg, Recv: "Ctx",
		Input:    []string{"BodyParser", "Params", "Query"},
		Response: []string{"JSON", "SendStatus", "Status", "SendString"}}},
}
