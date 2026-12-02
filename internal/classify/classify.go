package classify

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strings"

	"routeflow/internal/load"
	"routeflow/internal/model"
	"routeflow/internal/plugins"
	"routeflow/internal/routes"
	"routeflow/internal/rules"
)

type ifaceInfo struct {
	named  *types.Named
	method string
}

// Classifier classifies calls of one program.
type Classifier struct {
	p      *load.Program
	set    *rules.Set
	sinks  []SinkRule
	params map[*types.Var]model.ParamRef
	ifaces map[*model.Call]ifaceInfo
	impls  map[string]*types.Func // publishImpl cache
}

// New builds a classifier from the built-in plugins. sinks are matched before the plugins' sinks.
func New(p *load.Program, sinks []SinkRule) *Classifier {
	set := plugins.Default
	c := &Classifier{p: p, set: set, sinks: append(append([]SinkRule{}, sinks...), set.Sinks...),
		params: map[*types.Var]model.ParamRef{}, ifaces: map[*model.Call]ifaceInfo{}, impls: map[string]*types.Func{}}
	for id, n := range p.Funcs {
		if n.Sig == nil {
			continue
		}
		for i := 0; i < n.Sig.Params().Len(); i++ {
			c.params[n.Sig.Params().At(i)] = model.ParamRef{Func: id, Index: i}
		}
	}
	return c
}

// IfaceOf returns the interface and method of an interface call.
func (c *Classifier) IfaceOf(call *model.Call) (*types.Named, string) {
	i := c.ifaces[call]
	return i.named, i.method
}

func matchName(list []string, name string) bool { return methodMatch(list, name) }

func pkgPath(fn *types.Func) string {
	if fn.Pkg() == nil {
		return ""
	}
	return fn.Pkg().Path()
}

// Classify classifies one call; it returns nil for calls that are not interesting.
func (c *Classifier) Classify(pkg *load.Package, fn *load.FuncNode, call *ast.CallExpr) *model.Call {
	info := pkg.Info
	callee, recv := routes.Callee(info, call)
	out := c.base(pkg, call)

	if callee != nil {
		path, rname, name := pkgPath(callee), recvName(callee), callee.Name()
		for _, r := range c.set.Contexts {
			if r.Pkg != path || r.Recv != rname {
				continue
			}
			if matchName(r.Response, name) {
				out = c.response(out, info, call)
				// fiber: c.Status(404).JSON(x) takes the status of the inner call.
				if inner, ok := ast.Unparen(recv).(*ast.CallExpr); ok && out.Status == 0 && out.StatusParam == nil {
					if ifn, _ := routes.Callee(info, inner); ifn != nil && pkgPath(ifn) == path && matchName(r.Response, ifn.Name()) {
						in := c.response(&model.Call{}, info, inner)
						out.Status, out.StatusParam = in.Status, in.StatusParam
					}
				}
				return out
			}
			if matchName(r.Input, name) {
				out.Kind = model.CallInput
				return out
			}
		}
		if code, ok := rpcCode(c.set.Codes, callee, call); ok {
			out.Kind, out.Code = model.CallResponse, code
			return out
		}
		if path == "net/http" && rname == "" && name == "Error" {
			return c.response(out, info, call)
		}
		if path == "encoding/json" && rname == "Encoder" && name == "Encode" && writesResponse(info, recv) {
			return c.response(out, info, call)
		}
		for _, in := range c.set.Inputs {
			if strings.HasPrefix(path, in) {
				out.Kind = model.CallInput
				return out
			}
		}
		if s, r := matchSink(c.sinks, callee); s != nil {
			out.Kind, out.Sink = model.CallSink, s
			sqlArg(info, call, s)
			if s.IsPublish() {
				s.Topic, out.TopicParam = c.publishTopic(pkg, fn, callee, call)
			}
			if r.OnCall != nil {
				r.OnCall(pkg, call, s)
			}
			return out
		}
		if sig := callee.Type().(*types.Signature); sig.Recv() != nil {
			if named, ok := ifaceNamed(sig.Recv().Type()); ok {
				if c.p.InModule(named.Obj().Pkg()) {
					if impl := c.publishImpl(named, name); impl != nil { // module port over a producer: events.Publisher.Publish
						if sk, ok := MatchSink(c.sinks, impl); ok {
							out.Kind, out.Sink = model.CallSink, sk
							sk.Topic, out.TopicParam = c.publishTopic(pkg, fn, callee, call)
							return out
						}
					}
					out.Kind = model.CallInterface
					c.ifaces[out] = ifaceInfo{named: named, method: name}
					return out
				}
				return closureOrNil(out)
			}
		}
		if c.p.FuncOf(callee) != nil {
			out.Kind, out.Callee = model.CallModule, load.FuncIDOf(callee)
			return out
		}
		return closureOrNil(out)
	}

	// Calls through values.
	switch f := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		if v, ok := info.Uses[f].(*types.Var); ok {
			if ref, ok := c.params[v]; ok {
				out.Kind, out.Param = model.CallCallback, &ref
				return out
			}
			out.Kind = model.CallDynamic
			return out
		}
	case *ast.SelectorExpr, *ast.IndexExpr:
		if _, ok := info.TypeOf(call.Fun).Underlying().(*types.Signature); ok {
			out.Kind = model.CallDynamic
			return out
		}
	case *ast.FuncLit:
		if n := c.p.LitNode(f); n != nil {
			out.Kind, out.Callee = model.CallModule, n.ID // immediately invoked literal
			return out
		}
	}
	return nil
}

func closureOrNil(out *model.Call) *model.Call {
	if len(out.Closures) > 0 {
		out.Kind = model.CallClosure
		return out
	}
	return nil
}

func ifaceNamed(t types.Type) (*types.Named, bool) {
	n, ok := t.(*types.Named)
	if !ok {
		return nil, false
	}
	_, isIface := n.Underlying().(*types.Interface)
	return n, isIface
}

// base fills Text-independent facts: closures and per-arg facts.
func (c *Classifier) base(pkg *load.Package, call *ast.CallExpr) *model.Call {
	info := pkg.Info
	out := &model.Call{}
	for i, a := range call.Args {
		a = ast.Unparen(a)
		if tv, ok := info.Types[a]; ok && tv.Value != nil {
			out.Args = append(out.Args, model.ArgFact{Arg: i, Const: constText(tv.Value)})
			continue
		}
		switch x := a.(type) {
		case *ast.FuncLit:
			if n := c.p.LitNode(x); n != nil {
				out.Closures = append(out.Closures, model.ArgFunc{Arg: i, Func: n.ID})
			}
		case *ast.Ident, *ast.SelectorExpr:
			var id *ast.Ident
			if s, ok := x.(*ast.SelectorExpr); ok {
				id = s.Sel
			} else {
				id = x.(*ast.Ident)
			}
			switch o := info.Uses[id].(type) {
			case *types.Func:
				if c.p.FuncOf(o) != nil {
					out.Closures = append(out.Closures, model.ArgFunc{Arg: i, Func: load.FuncIDOf(o)})
				}
			case *types.Var:
				if ref, ok := c.params[o]; ok && id == x {
					r := ref
					out.Args = append(out.Args, model.ArgFact{Arg: i, Param: &r})
				}
			}
		}
	}
	return out
}

func constText(v constant.Value) string {
	if v.Kind() == constant.String {
		return constant.StringVal(v)
	}
	return v.ExactString()
}

// response sets the status: first const int in 100–599, else an int param.
func (c *Classifier) response(out *model.Call, info *types.Info, call *ast.CallExpr) *model.Call {
	out.Kind = model.CallResponse
	for _, a := range call.Args {
		if tv, ok := info.Types[a]; ok && tv.Value != nil && tv.Value.Kind() == constant.Int {
			if v, ok := constant.Int64Val(tv.Value); ok && v >= 100 && v <= 599 {
				out.Status = int(v)
				return out
			}
		}
	}
	for _, a := range call.Args {
		if id, ok := ast.Unparen(a).(*ast.Ident); ok {
			if v, ok := info.Uses[id].(*types.Var); ok {
				if bt, ok := v.Type().Underlying().(*types.Basic); ok && bt.Info()&types.IsInteger != 0 {
					if ref, ok := c.params[v]; ok {
						out.StatusParam = &ref
						return out
					}
				}
			}
		}
	}
	return out
}

// writesResponse reports whether recv is json.NewEncoder(w) with w an http.ResponseWriter.
func writesResponse(info *types.Info, recv ast.Expr) bool {
	call, ok := ast.Unparen(recv).(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return false
	}
	n, ok := info.TypeOf(call.Args[0]).(*types.Named)
	return ok && n.Obj().Name() == "ResponseWriter" && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == "net/http"
}

// sqlArg sets Op/Detail from the first constant string arg that looks like SQL.
func sqlArg(info *types.Info, call *ast.CallExpr, s *model.Sink) {
	for _, a := range call.Args {
		if v, ok := routes.ConstString(info, a); ok {
			if sum, ok := SQLSummary(v); ok {
				s.Op, s.Detail = sum, v
				return
			}
		}
	}
}
