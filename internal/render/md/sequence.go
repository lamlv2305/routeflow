package md

import (
	"fmt"
	"strings"

	"routeflow/internal/expand"
	"routeflow/internal/model"
)

type seq struct {
	lines   []string
	parts   map[string]string // name → alias
	order   []string
	max     int
	stopped bool
	callers []string // caller alias per open activation
}

func (q *seq) part(name string) string {
	if a, ok := q.parts[name]; ok {
		return a
	}
	a := fmt.Sprintf("P%d", len(q.order)+1)
	q.parts[name] = a
	q.order = append(q.order, name)
	return a
}

// add writes a line unless the budget is spent. It reports whether the line was written,
// so callers write the matching closer only for openers that exist.
func (q *seq) add(format string, args ...any) bool {
	if q.stopped {
		return false
	}
	if len(q.lines) >= q.max {
		q.stopped = true
		q.lines = append(q.lines, "Note over Client: … budget reached")
		return false
	}
	q.lines = append(q.lines, fmt.Sprintf(format, args...))
	return true
}

// close writes a closer; call it only when its opener was written.
func (q *seq) close(format string, args ...any) {
	q.lines = append(q.lines, fmt.Sprintf(format, args...))
}

// Sequence renders an expanded endpoint as a Mermaid sequence diagram.
func Sequence(ep *model.Endpoint, fr *expand.Frame, maxLines int) string {
	if maxLines <= 0 {
		maxLines = 600
	}
	q := &seq{parts: map[string]string{}, max: maxLines}
	if fr != nil {
		h := q.part(component(fr.Func))
		if q.add("Client->>+%s: %s", h, EscapeLabel(ep.Method+" "+ep.Path)) {
			q.frame(fr, h)
			q.close("%s-->>-Client: response", h)
		}
	}
	var b strings.Builder
	b.WriteString("sequenceDiagram\n  actor Client\n")
	for _, name := range q.order {
		fmt.Fprintf(&b, "  participant %s as %s\n", q.parts[name], EscapeLabel(name))
	}
	for _, l := range q.lines {
		b.WriteString("  " + l + "\n")
	}
	return b.String()
}

func component(f *model.Func) string {
	if f.Component != "" {
		return f.Component
	}
	return f.Pkg
}

func (q *seq) frame(fr *expand.Frame, me string) {
	q.steps(fr.Steps, me, false)
}

// steps renders steps run by participant me. nested is true inside alt/opt/loop blocks.
func (q *seq) steps(steps []*expand.XStep, me string, nested bool) {
	for _, x := range steps {
		q.step(x, me, nested)
	}
}

func (q *seq) block(kind, label string, body func()) {
	if !q.add("%s %s", kind, EscapeLabel(label)) {
		return
	}
	n := len(q.lines)
	body()
	if len(q.lines) == n {
		q.close("Note over Client: …")
	}
	q.close("end")
}

func (q *seq) step(x *expand.XStep, me string, nested bool) {
	s := x.Step
	switch s.Kind {
	case model.StepCall:
		q.call(x, me)
	case model.StepIf:
		if len(x.Else) == 0 {
			q.block("opt", s.Cond, func() { q.steps(x.Then, me, true) })
			return
		}
		if !q.add("alt %s", EscapeLabel(s.Cond)) {
			return
		}
		q.steps(x.Then, me, true)
		q.close("else")
		q.steps(x.Else, me, true)
		q.close("end")
	case model.StepSwitch:
		if len(x.Cases) == 0 || !q.add("alt %s", EscapeLabel(x.Cases[0].Label)) {
			return
		}
		for i, c := range x.Cases {
			if i > 0 {
				q.close("else %s", EscapeLabel(c.Label))
			}
			q.steps(c.Body, me, true)
		}
		q.close("end")
	case model.StepLoop:
		q.block("loop", s.Cond, func() { q.steps(x.Body, me, true) })
	case model.StepGo:
		q.block("par", "go", func() { q.steps(x.Body, me, true) })
	case model.StepDefer:
		q.block("opt", "deferred", func() { q.steps(x.Body, me, true) })
	case model.StepPanic:
		q.add("Note over %s: panic %s", me, EscapeLabel(s.Values))
	case model.StepReturn:
		// Nested returns leave the callee early; drawn without activation markers.
		if nested && len(q.callers) > 0 {
			caller := q.callers[len(q.callers)-1]
			if s.IsErr {
				q.add("%s--x%s: %s", me, caller, EscapeLabel(orDash(s.Values)))
			} else {
				q.add("%s-->>%s: %s", me, caller, EscapeLabel(orDash(s.Values)))
			}
		}
	}
}

func (q *seq) call(x *expand.XStep, me string) {
	c := x.Step.Call
	switch c.Kind {
	case model.CallSink:
		p := q.part(c.Sink.System)
		if q.add("%s->>+%s: %s", me, p, EscapeLabel(c.Sink.Op)) {
			q.close("%s-->>-%s: result", p, me)
		}
		return
	case model.CallInput:
		q.add("Note over %s: %s", me, EscapeLabel(c.Text))
		return
	case model.CallResponse:
		label := c.Text
		if x.Status > 0 {
			label = fmt.Sprintf("%d %s", x.Status, expand.MethodName(c.Text))
		} else if c.Code != "" {
			label = c.Code
		}
		q.add("%s-->>Client: %s", me, EscapeLabel(label))
		return
	}
	if len(x.Callees) == 0 {
		if x.Note == expand.NoteCollapsed {
			for _, f := range x.Collapsed {
				if f.Recv == "" {
					continue // pure helper: hidden (spec §4.3)
				}
				if p := q.part(component(f)); p != me {
					q.add("%s->>%s: %s", me, p, EscapeLabel(c.Text))
				}
			}
			return
		}
		if x.Note != "" && x.Note != expand.NoteCollapsed {
			q.add("Note over %s: %s %s", me, EscapeLabel(c.Text), noteText(x.Note))
		}
		for _, a := range x.After {
			q.block("par", "runs "+c.Text, func() { q.frame(a, me) })
		}
		return
	}
	render := func(callee *expand.Frame) {
		name := component(callee.Func)
		if c.Kind == model.CallCallback || strings.Contains(string(callee.Func.ID), "$") && name == q.nameOf(me) {
			q.frame(callee, me) // closures run in the caller's context
			return
		}
		p := q.part(name)
		if !q.add("%s->>+%s: %s", me, p, EscapeLabel(c.Text)) {
			return
		}
		q.callers = append(q.callers, me)
		q.steps(callee.Steps, p, false)
		q.callers = q.callers[:len(q.callers)-1]
		ret := lastReturn(callee.Func)
		if ret != nil && ret.IsErr {
			q.close("%s--x-%s: %s", p, me, EscapeLabel(orDash(ret.Values)))
		} else {
			v := ""
			if ret != nil {
				v = ret.Values
			}
			q.close("%s-->>-%s: %s", p, me, EscapeLabel(orDash(v)))
		}
	}
	if len(x.Callees) == 1 {
		render(x.Callees[0])
	} else if q.add("alt %s", EscapeLabel(title(x.Callees[0].Func))) {
		for i, callee := range x.Callees {
			if i > 0 {
				q.close("else %s", EscapeLabel(title(callee.Func)))
			}
			render(callee)
		}
		q.close("end")
	}
	for _, a := range x.After {
		q.block("par", "runs "+c.Text, func() { q.frame(a, me) })
	}
}

func (q *seq) nameOf(alias string) string {
	for n, a := range q.parts {
		if a == alias {
			return n
		}
	}
	return ""
}

func orDash(s string) string {
	if s == "" {
		return "done"
	}
	return s
}

// lastReturn is the func's last top-level return, if any.
func lastReturn(f *model.Func) *model.Step {
	for i := len(f.Body) - 1; i >= 0; i-- {
		if f.Body[i].Kind == model.StepReturn {
			return &f.Body[i]
		}
	}
	return nil
}
