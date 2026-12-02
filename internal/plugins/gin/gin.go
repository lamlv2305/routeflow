// Package gin teaches routeflow the gin router (github.com/gin-gonic/gin).
package gin

import "routeflow/internal/rules"

const pkg = "github.com/gin-gonic/gin"

var Plugin = rules.Plugin{
	Name: pkg, Tested: true,
	Routes: func() []rules.Route {
		var rs []rules.Route
		// IRoutes and IRouter: registration returns IRoutes, so g.POST(...).POST(...) chains through it.
		for _, recv := range []string{"RouterGroup", "IRoutes", "IRouter"} {
			for _, v := range []string{"GET", "POST", "PUT", "DELETE", "PATCH", "HEAD", "OPTIONS"} {
				rs = append(rs, rules.Route{Router: "gin", Pkg: pkg, Recv: recv, Name: v, Verb: v, MethodArg: -1, PathArg: 0, HandlerArg: -1})
			}
			rs = append(rs, rules.Route{Router: "gin", Pkg: pkg, Recv: recv, Name: "Handle", MethodArg: 0, PathArg: 1, HandlerArg: -1})
		}
		return rs
	}(),
	Groups: []rules.Group{{Pkg: pkg, Recv: "RouterGroup", Name: "Group", PrefixArg: 0, MWFrom: 1, FuncArg: -1}},
	Ctors:  []rules.Ctor{{Pkg: pkg, Name: "New"}, {Pkg: pkg, Name: "Default"}},
	Uses:   []rules.Use{{Pkg: pkg, Recv: "RouterGroup", Name: "Use"}, {Pkg: pkg, Recv: "IRoutes", Name: "Use"}, {Pkg: pkg, Recv: "IRouter", Name: "Use"}},
	Contexts: []rules.Context{{Pkg: pkg, Recv: "Context",
		Input:    []string{"Bind*", "ShouldBind*", "Param", "Query", "DefaultQuery", "PostForm", "FormFile", "GetHeader", "GetQuery"},
		Response: []string{"JSON", "Status", "String", "XML", "Data", "Redirect", "AbortWithStatus", "AbortWithStatusJSON", "IndentedJSON", "PureJSON", "NoContent"}}},
}
