// Package grpc teaches routeflow gRPC (google.golang.org/grpc): service registration, status codes
// and client calls named by their full method.
package grpc

import (
	"go/ast"
	"go/constant"
	"strings"

	"routeflow/internal/load"
	"routeflow/internal/model"
	"routeflow/internal/rules"
)

var Plugin = rules.Plugin{
	Name: "google.golang.org/grpc", Tested: true,
	Sinks: []rules.Sink{{Prefix: "google.golang.org/grpc", Kind: "rpc", System: "gRPC", Methods: []string{"Invoke", "NewStream"}, OnCall: methodName}},
	Codes: []rules.ErrCode{{Pkg: "google.golang.org/grpc/status", Names: []string{"Error", "Errorf"}}},
	RPCs:  []rules.RPCReg{{Kind: "grpc", NamePrefix: "Register", NameSuffix: "Server", IfaceArg: 1, IfaceSuffix: "Server"}},
}

// methodName names a generated client call by its method: cc.Invoke(ctx, "/pkg.Svc/Method", ...).
func methodName(pkg *load.Package, call *ast.CallExpr, s *model.Sink) {
	if s.Op != "Invoke" {
		return
	}
	for _, x := range call.Args {
		if tv, ok := pkg.Info.Types[x]; ok && tv.Value != nil && tv.Value.Kind() == constant.String {
			if m := constant.StringVal(tv.Value); strings.HasPrefix(m, "/") {
				s.Op = m
				return
			}
		}
	}
}
