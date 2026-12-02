// Package md renders endpoints as Markdown with Mermaid flowcharts and sequence diagrams.
package md

import (
	"fmt"
	"strings"

	"routeflow/internal/expand"
	"routeflow/internal/model"
)

const maxLabel = 80

var entities = strings.NewReplacer(
	"#", "#35;", `"`, "#quot;", "<", "#lt;", ">", "#gt;", "|", "#124;",
	"{", "#123;", "}", "#125;", "[", "#91;", "]", "#93;", "`", "#96;", ";", "#59;",
	"\n", " ", "\r", " ", "\t", " ",
)

// EscapeLabel makes text safe inside a quoted Mermaid label.
func EscapeLabel(s string) string {
	if r := []rune(s); len(r) > maxLabel {
		s = string(r[:maxLabel-1]) + "…"
	}
	return entities.Replace(s)
}

var layerColors = map[string]string{
	"handler":    "#e8f0fe",
	"service":    "#e6f4ea",
	"repository": "#fef7e0",
	"adapter":    "#f3e8fd",
	"domain":     "#f1f3f4",
}

const classDefs = `classDef ok fill:#d3f9d8,stroke:#2b8a3e,color:#1b4332
classDef warn fill:#fff3bf,stroke:#e67700,color:#5c3d00
classDef bad fill:#ffe3e3,stroke:#c92a2a,color:#5c0000
classDef sink fill:#e7f5ff,stroke:#1971c2,color:#0b3a66
classDef note fill:#f1f3f5,stroke:#adb5bd,color:#495057,stroke-dasharray:3 3`

type exit struct{ id, label string }

type flow struct {
	n      int
	sgs    []*subgraph
	edges  []string
	clicks []string
}

type subgraph struct {
	id, title, layer string
	lines            []string
}

func (f *flow) newID() string { f.n++; return fmt.Sprintf("n%d", f.n) }

func (f *flow) node(sg *subgraph, open, close, label, class string) string {
	id := f.newID()
	line := fmt.Sprintf("%s%s\"%s\"%s", id, open, EscapeLabel(label), close)
	if class != "" {
		line += ":::" + class
	}
	sg.lines = append(sg.lines, line)
	return id
}

func (f *flow) edge(from exit, to string) {
	if from.label != "" {
		f.edges = append(f.edges, fmt.Sprintf("%s -->|\"%s\"| %s", from.id, EscapeLabel(from.label), to))
		return
	}
	f.edges = append(f.edges, fmt.Sprintf("%s --> %s", from.id, to))
}

func (f *flow) link(froms []exit, to string) {
	for _, e := range froms {
		f.edge(e, to)
	}
}

// Flowchart renders an expanded endpoint. clicks are kept separate: they are for the HTML viewer only.
func Flowchart(title string, fr *expand.Frame) (string, []string) {
	f := &flow{}
	var b strings.Builder
	b.WriteString("flowchart TD\n")
	start := "start"
	startLine := fmt.Sprintf("%s([\"%s\"]):::ok", start, EscapeLabel(title))
	if fr != nil {
		entry, _, _ := f.frame(fr)
		if entry != "" {
			f.edges = append([]string{fmt.Sprintf("%s --> %s", start, entry)}, f.edges...)
		}
	}
	b.WriteString("  " + startLine + "\n")
	for _, sg := range f.sgs {
		fmt.Fprintf(&b, "  subgraph %s[\"%s\"]\n", sg.id, EscapeLabel(sg.title))
		for _, l := range sg.lines {
			b.WriteString("    " + l + "\n")
		}
		b.WriteString("  end\n")
	}
	for _, sg := range f.sgs {
		fmt.Fprintf(&b, "  style %s fill:%s,stroke:#999\n", sg.id, layerColors[sg.layer])
	}
	for l := range strings.SplitSeq(classDefs, "\n") {
		b.WriteString("  " + l + "\n")
	}
	for _, e := range f.edges {
		b.WriteString("  " + e + "\n")
	}
	return b.String(), f.clicks
}

func title(fn *model.Func) string {
	if fn.Component == "" {
		return fn.Name
	}
	if fn.Recv != "" {
		return fn.Component + "." + strings.TrimPrefix(strings.TrimPrefix(fn.Name, "(*"+fn.Recv+")."), fn.Recv+".")
	}
	return fn.Component + "." + fn.Name
}

// frame emits one inlined func. It returns its entry and all exits (fallthrough + returns).
func (f *flow) frame(fr *expand.Frame) (string, []exit, []exit) {
	sg := &subgraph{id: fmt.Sprintf("sg%d", len(f.sgs)+1), title: title(fr.Func), layer: fr.Func.Layer}
	f.sgs = append(f.sgs, sg)
	f.clicks = append(f.clicks, fmt.Sprintf("click %s call rfShow(\"%s\")", sg.id, fr.Func.ID))
	return f.steps(sg, fr, fr.Steps)
}

func (f *flow) steps(sg *subgraph, fr *expand.Frame, steps []*expand.XStep) (string, []exit, []exit) {
	entry := ""
	var fall, rets []exit
	first := true
	for _, x := range steps {
		e, fl, rt := f.step(sg, fr, x)
		if e == "" {
			continue
		}
		if first {
			entry, first = e, false
		} else {
			f.link(fall, e)
		}
		fall = fl
		rets = append(rets, rt...)
	}
	return entry, fall, rets
}

func statusClass(s int) string {
	switch {
	case s >= 500:
		return "bad"
	case s >= 400:
		return "warn"
	case s > 0:
		return "ok"
	}
	return ""
}

func (f *flow) step(sg *subgraph, fr *expand.Frame, x *expand.XStep) (string, []exit, []exit) {
	s := x.Step
	if x.Note == expand.NoteBudget {
		n := f.node(sg, "[", "]", noteText(x.Note), "note")
		return n, nil, nil
	}
	switch s.Kind {
	case model.StepCall:
		return f.call(sg, fr, x)
	case model.StepIf:
		d := f.node(sg, "{", "}", s.Cond, "")
		var fall, rets []exit
		for _, br := range []struct {
			steps []*expand.XStep
			label string
		}{{x.Then, "yes"}, {x.Else, "no"}} {
			e, fl, rt := f.steps(sg, fr, br.steps)
			if e == "" {
				fall = append(fall, exit{d, br.label})
				continue
			}
			f.edge(exit{d, br.label}, e)
			fall, rets = append(fall, fl...), append(rets, rt...)
		}
		return d, fall, rets
	case model.StepSwitch:
		label := s.Cond
		if label == "" {
			label = "switch"
		}
		d := f.node(sg, "{", "}", label, "")
		var fall, rets []exit
		hasDefault := false
		for _, c := range x.Cases {
			hasDefault = hasDefault || c.Label == "default"
			e, fl, rt := f.steps(sg, fr, c.Body)
			if e == "" {
				fall = append(fall, exit{d, c.Label})
				continue
			}
			f.edge(exit{d, c.Label}, e)
			fall, rets = append(fall, fl...), append(rets, rt...)
		}
		if !hasDefault {
			fall = append(fall, exit{d, "other"})
		}
		return d, fall, rets
	case model.StepLoop:
		l := f.node(sg, "{{", "}}", s.Cond, "")
		e, fl, rt := f.steps(sg, fr, x.Body)
		if e != "" {
			f.edge(exit{l, ""}, e)
			for _, b := range fl {
				f.edges = append(f.edges, fmt.Sprintf("%s -.-> %s", b.id, l))
			}
		}
		return l, []exit{{l, "done"}}, rt
	case model.StepGo, model.StepDefer:
		n := f.node(sg, "[", "]", string(s.Kind), "note")
		if e, _, _ := f.steps(sg, fr, x.Body); e != "" {
			f.edges = append(f.edges, fmt.Sprintf("%s -.-> %s", n, e))
		}
		return n, []exit{{n, ""}}, nil
	case model.StepReturn:
		label := "return"
		if s.Values != "" {
			label += " " + s.Values
		}
		if s.IsErr {
			n := f.node(sg, "([", "])", label, "bad")
			return n, nil, []exit{{n, ""}}
		}
		n := f.node(sg, "([", "])", label, "")
		return n, nil, []exit{{n, ""}}
	case model.StepPanic:
		n := f.node(sg, "([", "])", "panic "+s.Values, "bad")
		return n, nil, nil
	}
	return "", nil, nil
}

func (f *flow) call(sg *subgraph, fr *expand.Frame, x *expand.XStep) (string, []exit, []exit) {
	c := x.Step.Call
	label := c.Text
	if x.Step.Assign != "" {
		label = x.Step.Assign + " = " + label
	}
	var n string
	switch c.Kind {
	case model.CallSink:
		text := c.Sink.System + ": " + c.Sink.Op
		switch c.Sink.Kind {
		case "db", "cache", "storage":
			n = f.node(sg, "[(", ")]", text, "sink")
		case "mq":
			n = f.node(sg, ">", "]", text, "sink")
		default:
			n = f.node(sg, "[/", "/]", text, "sink")
		}
		if c.Sink.Detail != "" {
			f.clicks = append(f.clicks, fmt.Sprintf("click %s call rfShow(\"%s\")", n, fr.Func.ID))
		}
	case model.CallInput:
		n = f.node(sg, "[/", "/]", label, "")
	case model.CallResponse:
		if x.Status > 0 {
			label = fmt.Sprintf("%d %s", x.Status, expand.MethodName(c.Text))
		}
		n = f.node(sg, "([", "])", label, statusClass(x.Status))
	case model.CallInterface:
		n = f.node(sg, "{{", "}}", label, "")
	default:
		n = f.node(sg, "[", "]", label, "")
	}
	fall := []exit{{n, ""}}
	var rets []exit

	if x.Note != "" && x.Note != expand.NoteCollapsed {
		note := f.node(sg, "[", "]", noteText(x.Note), "note")
		f.edge(exit{n, ""}, note)
		fall = []exit{{note, ""}}
	}
	if len(x.Callees) > 0 {
		from := []exit{{n, ""}}
		for _, d := range x.Decor {
			dn := f.node(sg, "[", "]", title(d)+" (decorator)", "note")
			f.link(from, dn)
			from = []exit{{dn, ""}}
		}
		fall = nil
		for _, callee := range x.Callees {
			e, fl, rt := f.frame(callee)
			if e == "" {
				fall = append(fall, from...)
				continue
			}
			f.link(from, e)
			fall = append(append(fall, fl...), rt...)
		}
		if len(fall) == 0 {
			fall = from
		}
	}
	for _, a := range x.After {
		if e, _, _ := f.frame(a); e != "" {
			f.edges = append(f.edges, fmt.Sprintf("%s -.->|\"runs\"| %s", n, e))
		}
	}
	return n, fall, rets
}

func noteText(n string) string {
	switch n {
	case expand.NoteRecursive:
		return "↻ recursive"
	case expand.NoteDepth:
		return "… depth limit"
	case expand.NoteBudget:
		return "… budget reached"
	case expand.NoteDynamic:
		return "dynamic call"
	}
	return n
}
