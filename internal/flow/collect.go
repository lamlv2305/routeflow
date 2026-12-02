package flow

import (
	"slices"

	"routeflow/internal/load"
	"routeflow/internal/model"
)

// Resolve is called on each interface call right after its func is built,
// before the worklist reads Targets.
type Resolve func(call *model.Call)

// Collect builds every func reachable from roots. resolve may be nil.
func Collect(p *load.Program, roots []model.FuncID, cls Classifier, resolve Resolve) map[model.FuncID]*model.Func {
	children := map[model.FuncID][]model.FuncID{}
	for id, n := range p.Funcs {
		if n.Parent != "" {
			children[n.Parent] = append(children[n.Parent], id)
		}
	}
	for _, c := range children {
		slices.Sort(c)
	}

	out := map[model.FuncID]*model.Func{}
	work := append([]model.FuncID(nil), roots...)
	push := func(id model.FuncID) {
		if id != "" && out[id] == nil && p.Funcs[id] != nil {
			work = append(work, id)
		}
	}
	for len(work) > 0 {
		id := work[len(work)-1]
		work = work[:len(work)-1]
		node := p.Funcs[id]
		if node == nil || out[id] != nil {
			continue
		}
		f := Build(p, node, cls)
		out[id] = f
		WalkCalls(f.Body, func(c *model.Call) {
			if c.Kind == model.CallInterface && resolve != nil {
				resolve(c)
			}
			push(c.Callee)
			for _, t := range c.Targets {
				push(t.Func)
				for _, d := range t.Decorators {
					push(d)
				}
			}
			for _, a := range c.Closures {
				push(a.Func)
			}
		})
		for _, ch := range children[id] {
			push(ch)
		}
	}
	return out
}

// WalkCalls visits every call in a step tree.
func WalkCalls(steps []model.Step, f func(*model.Call)) {
	for i := range steps {
		s := &steps[i]
		if s.Call != nil {
			f(s.Call)
		}
		WalkCalls(s.Then, f)
		WalkCalls(s.Else, f)
		WalkCalls(s.Body, f)
		for j := range s.Cases {
			WalkCalls(s.Cases[j].Body, f)
		}
	}
}
