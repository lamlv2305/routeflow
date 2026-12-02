// Package rules defines what a library plugin teaches routeflow: how its routers register
// handlers, which calls are I/O, how consumers and jobs are wired, and code hooks for the
// cases a table cannot express. Plugins live in internal/plugins; this package is the
// contract between them and the analysis.
package rules

import (
	"go/ast"
	"go/types"

	"routeflow/internal/load"
	"routeflow/internal/model"
)

// Plugin is everything routeflow knows about one library. Name is the import path family
// it covers; Tested is true when testdata/shop uses the library, so the test suite runs the
// plugin (plugins_test.go enforces this). Untested plugins are prefix rules nobody has checked.
type Plugin struct {
	Name   string
	Tested bool

	Routes   []Route
	Groups   []Group
	Mounts   []Mount
	Ctors    []Ctor
	Uses     []Use
	Contexts []Context
	Inputs   []string // package prefixes whose calls read request input (validators)

	Sinks     []Sink
	Codes     []ErrCode
	RPCs      []RPCReg
	Consumers []Consumer
	Jobs      []Job

	// Schedule describes a schedule argument built by a call into this library
	// (gocron.CronJob(spec, ...) -> "cron spec"), or returns "".
	Schedule func(a Analyzer, pkg *load.Package, fn *types.Func, call *ast.CallExpr) string
}

// Analyzer is the part of the analysis that plugin hooks may call.
type Analyzer interface {
	// Strings resolves e to constant strings, following locals and struct tag defaults.
	Strings(pkg *load.Package, e ast.Expr) []string
}

// Route describes one route-registering func or method.
type Route struct {
	Router     string
	Pkg        string // package path of the receiver type (or of the func if Recv == "")
	Recv       string // declared receiver type name; "" = package func
	Name       string
	Verb       string // fixed verb, "" if from MethodArg or pattern
	MethodArg  int    // -1 if none
	PathArg    int
	HandlerArg int  // -1 = last arg
	Pattern    bool // net/http: "GET /x/{id}"
}

// Group describes a call that derives a sub-router: X.Group(prefix, mw...).
type Group struct {
	Pkg, Recv, Name string
	PrefixArg       int // -1 = no prefix
	MWFrom          int // first middleware arg, -1 = none
	FuncArg         int // func(r Router) arg whose param gets the sub-router, -1 = none
}

// Mount is a method that serves a sub-router under a prefix: X.Mount(prefix, sub).
type Mount struct {
	Pkg, Recv, Name   string
	PrefixArg, SubArg int
}

// Ctor is a func that returns a fresh root router.
type Ctor struct{ Pkg, Name string }

// Use is a method that adds middleware to a router.
type Use struct{ Pkg, Recv, Name string }

// Context lists input and response methods of a router context type.
type Context struct {
	Pkg, Recv       string
	Input, Response []string // "Bind*" matches by prefix
}

// Sink marks calls into a package as I/O. The longest Prefix wins; on a tie the earlier rule wins.
type Sink struct {
	Prefix, Kind, System string
	Recv                 []string // empty = any receiver (or package func)
	Methods              []string // empty = any; "Call*" matches by prefix
	// OnMatch adjusts the sink from the callee's package path (AWS service names).
	OnMatch func(path string, s *model.Sink)
	// OnCall adjusts the sink from the call (gRPC and Connect method names).
	OnCall func(pkg *load.Package, call *ast.CallExpr, s *model.Sink)
}

// ErrCode is a func that builds an RPC error from a code selector: status.Error(codes.NotFound, ...).
type ErrCode struct {
	Pkg   string
	Names []string
	Trim  string // prefix to drop from the code name ("Code" for connect.CodeNotFound)
}

// RPCReg matches a generated service registration: RegisterXServer(s, impl) or NewXHandler(impl).
type RPCReg struct {
	Kind                   string // "grpc" | "connect"
	NamePrefix, NameSuffix string
	PkgSuffix              string // callee package path must end with this ("" = any)
	IfaceArg               int    // arg holding the service interface value
	IfaceSuffix            string // service interface name suffix
}

// Consumer is a call that subscribes a handler to topics.
type Consumer struct {
	Pkg, Recv, Name, System string
	Topics, Group, Handler  int    // arg indexes; -1 = none
	Method                  string // handler is a value whose Method handles messages
}

// Job is a call that schedules a func.
type Job struct {
	Pkg, Recv, Name, Router string
	Def, Task               int    // schedule arg and task arg
	Method                  string // task is a value whose Method runs
	Wrap                    string // func in Pkg that wraps the task as its first arg (gocron NewTask)
}

// Set is the merged rules of the active plugins, in plugin order.
type Set struct {
	Plugins   []Plugin
	Routes    []Route
	Groups    []Group
	Mounts    []Mount
	Ctors     []Ctor
	Uses      []Use
	Contexts  []Context
	Inputs    []string
	Sinks     []Sink
	Codes     []ErrCode
	RPCs      []RPCReg
	Consumers []Consumer
	Jobs      []Job
}

// Merge combines plugins in order.
func Merge(ps ...Plugin) *Set {
	s := &Set{Plugins: ps}
	for _, p := range ps {
		s.Routes = append(s.Routes, p.Routes...)
		s.Groups = append(s.Groups, p.Groups...)
		s.Mounts = append(s.Mounts, p.Mounts...)
		s.Ctors = append(s.Ctors, p.Ctors...)
		s.Uses = append(s.Uses, p.Uses...)
		s.Contexts = append(s.Contexts, p.Contexts...)
		s.Inputs = append(s.Inputs, p.Inputs...)
		s.Sinks = append(s.Sinks, p.Sinks...)
		s.Codes = append(s.Codes, p.Codes...)
		s.RPCs = append(s.RPCs, p.RPCs...)
		s.Consumers = append(s.Consumers, p.Consumers...)
		s.Jobs = append(s.Jobs, p.Jobs...)
	}
	return s
}

// RecvName returns the declared receiver type name of fn ("" for package funcs).
func RecvName(fn *types.Func) string {
	sig, ok := fn.Type().(*types.Signature)
	if !ok || sig.Recv() == nil {
		return ""
	}
	t := sig.Recv().Type()
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	if n, ok := t.(*types.Named); ok {
		return n.Obj().Name()
	}
	return ""
}

// PkgPath returns fn's package path, "" for builtins.
func PkgPath(fn *types.Func) string {
	if fn == nil || fn.Pkg() == nil {
		return ""
	}
	return fn.Pkg().Path()
}
