// Package gorillamux teaches routeflow the gorilla/mux router (github.com/gorilla/mux).
package gorillamux

import "routeflow/internal/rules"

const pkg = "github.com/gorilla/mux"

var Plugin = rules.Plugin{
	Name: pkg, Tested: true,
	Routes: []rules.Route{
		{Router: "gorilla", Pkg: pkg, Recv: "Router", Name: "Handle", Verb: "ANY", MethodArg: -1, PathArg: 0, HandlerArg: 1},
		{Router: "gorilla", Pkg: pkg, Recv: "Router", Name: "HandleFunc", Verb: "ANY", MethodArg: -1, PathArg: 0, HandlerArg: 1},
	},
	Groups: []rules.Group{
		{Pkg: pkg, Recv: "Router", Name: "PathPrefix", PrefixArg: 0, MWFrom: -1, FuncArg: -1},
		{Pkg: pkg, Recv: "Route", Name: "Subrouter", PrefixArg: -1, MWFrom: -1, FuncArg: -1},
	},
	Ctors:    []rules.Ctor{{Pkg: pkg, Name: "NewRouter"}},
	Uses:     []rules.Use{{Pkg: pkg, Recv: "Router", Name: "Use"}},
	Contexts: []rules.Context{{Pkg: pkg, Input: []string{"Vars"}}},
}
