// Package nethttp teaches routeflow the standard library HTTP server and client (net/http), plus
// the stdlib request readers it uses (net/url, encoding/json).
package nethttp

import "routeflow/internal/rules"

const pkg = "net/http"

var Plugin = rules.Plugin{
	Name: pkg, Tested: true,
	Routes: []rules.Route{
		{Router: "nethttp", Pkg: pkg, Recv: "ServeMux", Name: "Handle", MethodArg: -1, PathArg: 0, HandlerArg: 1, Pattern: true},
		{Router: "nethttp", Pkg: pkg, Recv: "ServeMux", Name: "HandleFunc", MethodArg: -1, PathArg: 0, HandlerArg: 1, Pattern: true},
		{Router: "nethttp", Pkg: pkg, Name: "Handle", MethodArg: -1, PathArg: 0, HandlerArg: 1, Pattern: true},
		{Router: "nethttp", Pkg: pkg, Name: "HandleFunc", MethodArg: -1, PathArg: 0, HandlerArg: 1, Pattern: true},
	},
	Ctors: []rules.Ctor{{Pkg: pkg, Name: "NewServeMux"}},
	Contexts: []rules.Context{
		{Pkg: pkg, Recv: "Request", Input: []string{"PathValue", "FormValue", "ParseForm", "ParseMultipartForm", "PostFormValue"}},
		{Pkg: "net/url", Recv: "URL", Input: []string{"Query"}},
		{Pkg: "encoding/json", Recv: "Decoder", Input: []string{"Decode"}},
		{Pkg: pkg, Recv: "ResponseWriter", Response: []string{"WriteHeader", "Write"}},
	},
	Sinks: []rules.Sink{{Prefix: pkg, Kind: "http", System: "HTTP", Recv: []string{"Client", ""}, Methods: []string{"Do", "Get", "Post", "PostForm", "Head"}}},
}
