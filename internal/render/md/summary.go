package md

import (
	"fmt"
	"strings"

	"routeflow/internal/expand"
	"routeflow/internal/model"
)

// maxSummaryNodes keeps summaries readable; deeper calls collapse into "+N more".
const maxSummaryNodes = 40

func method(f *model.Func) string {
	n := f.Name
	if i := strings.LastIndexByte(n, '.'); i >= 0 {
		n = n[i+1:]
	}
	return n
}

func edgeNote(c *expand.CNode, idx, siblings int) string {
	var parts []string
	if siblings > 1 {
		parts = append(parts, fmt.Sprint(idx))
	}
	if c.Count > 1 {
		parts = append(parts, fmt.Sprintf("×%d", c.Count))
	}
	if c.Alt {
		parts = append(parts, "impl")
	}
	if c.Cond {
		parts = append(parts, "if")
	}
	return strings.Join(parts, " · ")
}

func sinkLabel(s expand.CSink) string {
	l := s.System + ": " + s.Op
	if s.Count > 1 {
		l += fmt.Sprintf(" ×%d", s.Count)
	}
	return l
}

func respLine(rs []model.Response) string {
	var parts []string
	for _, r := range rs {
		parts = append(parts, r.Label)
	}
	return strings.Join(parts, " · ")
}

// SummaryFlow draws one box per function that reaches I/O or a response.
func SummaryFlow(ep *model.Endpoint, root *expand.CNode) string {
	var b strings.Builder
	var edges []string
	b.WriteString("flowchart LR\n")
	fmt.Fprintf(&b, "  client([\"%s\"]):::ok\n", EscapeLabel(ep.Method+" "+ep.Path))
	if root == nil {
		return b.String()
	}
	n, budget := 0, maxSummaryNodes
	var walk func(c *expand.CNode) string
	walk = func(c *expand.CNode) string {
		n++
		id := fmt.Sprintf("n%d", n)
		budget--
		label := EscapeLabel(method(c.Func)) + "<br/>" + EscapeLabel(c.Func.Component)
		fmt.Fprintf(&b, "  %s[\"%s\"]:::%s\n", id, label, layerClass(c.Func.Layer))
		for _, s := range c.Sinks {
			n++
			sid := fmt.Sprintf("n%d", n)
			budget--
			open, close := "[(\"", "\")]"
			if s.Kind == "mq" {
				open, close = ">\"", "\"]"
			} else if s.Kind != "db" && s.Kind != "cache" && s.Kind != "storage" {
				open, close = "[/\"", "\"/]"
			}
			fmt.Fprintf(&b, "  %s%s%s%s:::sink\n", sid, open, EscapeLabel(sinkLabel(s)), close)
			edges = append(edges, fmt.Sprintf("%s --- %s", id, sid))
		}
		for i, ch := range c.Children {
			if budget <= 0 {
				n++
				mid := fmt.Sprintf("n%d", n)
				fmt.Fprintf(&b, "  %s[\"+%d more\"]:::note\n", mid, len(c.Children)-i)
				edges = append(edges, fmt.Sprintf("%s -.-> %s", id, mid))
				break
			}
			cid := walk(ch)
			arrow := "-->"
			if ch.Cond {
				arrow = "-.->"
			}
			if note := edgeNote(ch, i+1, len(c.Children)); note != "" {
				edges = append(edges, fmt.Sprintf("%s %s|\"%s\"| %s", id, arrow, EscapeLabel(note), cid))
			} else {
				edges = append(edges, fmt.Sprintf("%s %s %s", id, arrow, cid))
			}
		}
		return id
	}
	top := walk(root)
	edges = append([]string{"client --> " + top}, edges...)
	if len(ep.Responses) > 0 {
		fmt.Fprintf(&b, "  resp([\"%s\"]):::%s\n", EscapeLabel(respLine(ep.Responses)), respClass(ep.Responses))
		edges = append(edges, top+" -.-> resp")
	}
	for l := range strings.SplitSeq(summaryClassDefs, "\n") {
		b.WriteString("  " + l + "\n")
	}
	for _, e := range edges {
		b.WriteString("  " + e + "\n")
	}
	return b.String()
}

func layerClass(layer string) string {
	if layer == "" {
		return "domain"
	}
	return layer
}

func respClass(rs []model.Response) string {
	for _, r := range rs {
		if !r.IsErr {
			return "ok"
		}
	}
	return "warn"
}

var summaryClassDefs = strings.Join([]string{
	"classDef handler fill:#dbe4ff,stroke:#4263eb,color:#1c2b6b",
	"classDef service fill:#d3f9d8,stroke:#2b8a3e,color:#1b4332",
	"classDef repository fill:#fff3bf,stroke:#e67700,color:#5c3d00",
	"classDef adapter fill:#f3d9fa,stroke:#9c36b5,color:#4a1259",
	"classDef domain fill:#f1f3f5,stroke:#868e96,color:#343a40",
	classDefs,
}, "\n")

// SummarySeq draws the same tree as a sequence: one message per function call, sinks as
// plain messages, and no control-flow blocks.
func SummarySeq(ep *model.Endpoint, root *expand.CNode) string {
	q := &seq{parts: map[string]string{}, max: 1 << 30}
	if root != nil {
		h := q.part(component(root.Func))
		q.add("Client->>+%s: %s", h, EscapeLabel(ep.Method+" "+ep.Path))
		var walk func(c *expand.CNode, me string)
		walk = func(c *expand.CNode, me string) {
			for _, s := range c.Sinks {
				q.add("%s->>%s: %s", me, q.part(s.System), EscapeLabel(sinkLabel(s)[len(s.System)+2:]))
			}
			for i, ch := range c.Children {
				p := q.part(component(ch.Func))
				label := method(ch.Func)
				if note := edgeNote(ch, i+1, 0); note != "" {
					label += " (" + note + ")"
				}
				q.add("%s->>+%s: %s", me, p, EscapeLabel(label))
				walk(ch, p)
				if ch.Errors {
					q.close("%s--x-%s: result / err", p, me)
				} else {
					q.close("%s-->>-%s: result", p, me)
				}
			}
		}
		walk(root, h)
		resp := respLine(ep.Responses)
		if resp == "" {
			resp = "response"
		}
		q.close("%s-->>-Client: %s", h, EscapeLabel(resp))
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
