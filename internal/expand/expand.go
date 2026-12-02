// Package expand inlines an endpoint's call tree, binding func and int params across calls.
package expand

import (
	"slices"
	"strconv"

	"routeflow/internal/model"
)

type Options struct {
	Depth, MaxNodes int
	HideLeaf        bool
}

// Frame is one inlined func.
type Frame struct {
	Func  *model.Func
	Steps []*XStep
}

// XStep is a step of one endpoint's expansion. Step is shared and never mutated.
type XStep struct {
	Step             *model.Step
	Then, Else, Body []*XStep
	Cases            []XCase
	Callees          []*Frame      // >1 = alternatives
	Decor            []*model.Func // decorators passed on the way to Callees
	After            []*Frame      // closures drawn right after the call
	Collapsed        []*model.Func // leaf callees shown collapsed
	Note             string        // "recursive" | "depth" | "budget" | "collapsed" | "dynamic"
	Status           int
	Topic            string // mq publish topic, resolved along this call path
}

type XCase struct {
	Label string
	Body  []*XStep
}

const (
	NoteRecursive = "recursive"
	NoteDepth     = "depth"
	NoteBudget    = "budget"
	NoteCollapsed = "collapsed"
	NoteDynamic   = "dynamic"
)

type expander struct {
	out    *model.Output
	opt    Options
	count  int
	stack  []model.FuncID
	budget bool
}

// Endpoint expands ep. It returns nil when the handler func is unknown.
func Endpoint(out *model.Output, ep *model.Endpoint, opt Options) *Frame {
	if opt.Depth <= 0 {
		opt.Depth = 10
	}
	if opt.MaxNodes <= 0 {
		opt.MaxNodes = 350
	}
	e := &expander{out: out, opt: opt}
	root := &Scope{}
	if ep.Factory != "" {
		for _, b := range ep.Bound {
			ref := model.ParamRef{Func: ep.Factory, Index: b.Param}
			if b.Func != "" {
				root.setFunc(ref, Bound{Func: b.Func, Def: root, Used: new(bool)})
			}
			if b.Const != "" {
				root.setInt(ref, b.Const)
			}
		}
	}
	return e.frame(ep.Func, root, 0)
}

func (e *expander) frame(id model.FuncID, sc *Scope, depth int) *Frame {
	f := e.out.Funcs[id]
	if f == nil {
		return nil
	}
	e.stack = append(e.stack, id)
	fr := &Frame{Func: f, Steps: e.steps(f.Body, sc, depth)}
	e.stack = e.stack[:len(e.stack)-1]
	return fr
}

func (e *expander) onStack(id model.FuncID) bool {
	return slices.Contains(e.stack, id)
}

func (e *expander) steps(list []model.Step, sc *Scope, depth int) []*XStep {
	var out []*XStep
	for i := range list {
		if e.count >= e.opt.MaxNodes {
			if !e.budget {
				e.budget = true
				out = append(out, &XStep{Step: &list[i], Note: NoteBudget})
			}
			break
		}
		e.count++
		s := &list[i]
		x := &XStep{Step: s}
		switch s.Kind {
		case model.StepCall:
			if !e.call(x, sc, depth) {
				continue
			}
		case model.StepIf:
			x.Then = e.steps(s.Then, sc, depth)
			x.Else = e.steps(s.Else, sc, depth)
		case model.StepSwitch:
			for _, c := range s.Cases {
				x.Cases = append(x.Cases, XCase{Label: c.Label, Body: e.steps(c.Body, sc, depth)})
			}
		case model.StepLoop, model.StepGo, model.StepDefer:
			x.Body = e.steps(s.Body, sc, depth)
		}
		out = append(out, x)
	}
	return out
}

// callScope binds the callee's params from the call's args.
func callScope(callee model.FuncID, c *model.Call, sc *Scope, parent *Scope) (*Scope, []Bound) {
	ns := &Scope{Parent: parent}
	var passed []Bound
	for _, a := range c.Closures {
		b := Bound{Func: a.Func, Def: sc, Used: new(bool)}
		ns.setFunc(model.ParamRef{Func: callee, Index: a.Arg}, b)
		passed = append(passed, b)
	}
	for _, a := range c.Args {
		ref := model.ParamRef{Func: callee, Index: a.Arg}
		if a.Const != "" {
			ns.setInt(ref, a.Const)
		}
		if a.Param != nil {
			if b, ok := sc.Func(*a.Param); ok {
				ns.setFunc(ref, b)
			}
			if v, ok := sc.Int(*a.Param); ok {
				ns.setInt(ref, v)
			}
		}
	}
	return ns, passed
}

// call expands a call step. It returns false when the step should be dropped.
func (e *expander) call(x *XStep, sc *Scope, depth int) bool {
	c := x.Step.Call
	switch c.Kind {
	case model.CallSink:
		if c.Sink != nil {
			x.Topic = c.Sink.Topic
			if c.TopicParam != nil {
				x.Topic, _ = sc.Int(*c.TopicParam)
			}
		}
	case model.CallResponse:
		x.Status = c.Status
		if c.StatusParam != nil {
			if v, ok := sc.Int(*c.StatusParam); ok {
				x.Status, _ = strconv.Atoi(v)
			}
		}
		return true
	case model.CallDynamic:
		x.Note = NoteDynamic
		return true
	}

	var targets []model.Target
	switch c.Kind {
	case model.CallModule:
		targets = []model.Target{{Func: c.Callee}}
	case model.CallInterface:
		targets = c.Targets
	case model.CallCallback:
		b, ok := sc.Func(*c.Param)
		if !ok {
			x.Note = NoteDynamic
			return true
		}
		*b.Used = true
		ns, passed := callScope(b.Func, c, sc, b.Def)
		e.expandInto(x, b.Func, ns, depth)
		e.after(x, passed, sc, depth)
		return true
	}

	var passed []Bound
	for _, t := range targets {
		callee := e.out.Funcs[t.Func]
		if callee == nil {
			continue
		}
		if callee.Leaf {
			if e.opt.HideLeaf {
				return false
			}
			x.Note = NoteCollapsed
			x.Collapsed = append(x.Collapsed, callee)
			continue
		}
		for _, d := range t.Decorators {
			if f := e.out.Funcs[d]; f != nil && len(x.Decor) < len(t.Decorators) {
				x.Decor = append(x.Decor, f)
			}
		}
		parent := (*Scope)(nil)
		if c.Kind == model.CallModule && isLiteral(t.Func) {
			parent = sc
		}
		ns, p := callScope(t.Func, c, sc, parent)
		passed = append(passed, p...)
		e.expandInto(x, t.Func, ns, depth)
	}
	if len(targets) == 0 {
		// closure / external call: passed closures were never run by a known callee
		_, passed = callScope("", c, sc, nil)
	}
	e.after(x, passed, sc, depth)
	return true
}

func isLiteral(id model.FuncID) bool {
	for i := len(id) - 1; i >= 0; i-- {
		if id[i] == '$' {
			return true
		}
		if id[i] < '0' || id[i] > '9' {
			return false
		}
	}
	return false
}

func (e *expander) expandInto(x *XStep, id model.FuncID, ns *Scope, depth int) {
	switch {
	case e.onStack(id):
		x.Note = NoteRecursive
	case depth+1 > e.opt.Depth:
		x.Note = NoteDepth
	default:
		if fr := e.frame(id, ns, depth+1); fr != nil {
			x.Callees = append(x.Callees, fr)
		}
	}
}

// after draws closures that were passed but never run by an expanded callee.
func (e *expander) after(x *XStep, passed []Bound, sc *Scope, depth int) {
	seen := map[model.FuncID]bool{}
	for _, b := range passed {
		if *b.Used || seen[b.Func] || e.onStack(b.Func) || depth+1 > e.opt.Depth {
			continue
		}
		seen[b.Func] = true
		*b.Used = true
		if fr := e.frame(b.Func, &Scope{Parent: sc}, depth+1); fr != nil {
			x.After = append(x.After, fr)
		}
	}
}
