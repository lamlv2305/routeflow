package md

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"routeflow/internal/expand"
	"routeflow/internal/model"
)

func TestEscapeLabel(t *testing.T) {
	got := EscapeLabel("a \"b\" <c> |d| {e} [f] x;y #z `q`\nnext")
	raw := regexp.MustCompile(`#\w+;`).ReplaceAllString(got, "")
	for _, bad := range []string{`"`, "<", ">", "|", "{", "}", "[", "]", ";", "`", "\n", "#"} {
		if strings.Contains(raw, bad) {
			t.Fatalf("%q still has %q", got, bad)
		}
	}
	if !strings.Contains(got, "#35;z") || strings.Contains(got, "#35;quot;") {
		t.Fatalf("# escaped wrong: %q", got)
	}
}

// sample: handler h → service s with an early error return, then a 200 response.
func sample() (*model.Endpoint, *expand.Frame) {
	svcFn := &model.Func{ID: "s", Name: "(*svc).Do", Recv: "svc", Component: "pkg.svc", Layer: "service", Body: []model.Step{
		{Kind: model.StepIf, Cond: "err != nil", Then: []model.Step{{Kind: model.StepReturn, Values: "err", IsErr: true}}},
		{Kind: model.StepCall, Call: &model.Call{Kind: model.CallSink, Text: "db.Exec(q)", Sink: &model.Sink{Kind: "db", System: "SQL DB", Op: "UPDATE users", Detail: "UPDATE users SET x=1"}}},
		{Kind: model.StepReturn, Values: "nil"},
	}}
	hFn := &model.Func{ID: "h", Name: "(*Handler).Do", Recv: "Handler", Component: "api.Handler", Layer: "handler", Body: []model.Step{
		{Kind: model.StepCall, Assign: "err", Call: &model.Call{Kind: model.CallModule, Callee: "s", Text: "h.svc.Do(ctx)"}},
		{Kind: model.StepIf, Cond: "err != nil", Then: []model.Step{{Kind: model.StepCall, Call: &model.Call{Kind: model.CallResponse, Status: 500, Text: "c.JSON(500, err)"}}, {Kind: model.StepReturn}}},
		{Kind: model.StepCall, Call: &model.Call{Kind: model.CallResponse, Status: 200, Text: "c.JSON(200, x)"}},
	}}
	out := &model.Output{Funcs: map[model.FuncID]*model.Func{"h": hFn, "s": svcFn}}
	ep := &model.Endpoint{Method: "PUT", Path: "/x/:id", Func: "h"}
	return ep, expand.Endpoint(out, ep, expand.Options{})
}

func TestFlowchartEdgesLast(t *testing.T) {
	ep, fr := sample()
	text, clicks := Flowchart(ep.Method+" "+ep.Path, fr)
	lines := strings.Split(strings.TrimSpace(text), "\n")
	seenEdge := false
	for _, l := range lines {
		isEdge := strings.Contains(l, "-->") || strings.Contains(l, "-.->")
		if seenEdge && !isEdge {
			t.Fatalf("non-edge line after edges: %q", l)
		}
		seenEdge = seenEdge || isEdge
	}
	if strings.Contains(text, "click") {
		t.Fatal("click line in mermaid text")
	}
	if len(clicks) == 0 {
		t.Fatal("no clicks for HTML")
	}
}

func TestSequenceActivationsBalanced(t *testing.T) {
	ep, fr := sample()
	text := Sequence(ep, fr, 600)
	on := strings.Count(text, "->>+")
	off := strings.Count(text, "-->>-") + strings.Count(text, "--x-")
	if on != off || on == 0 {
		t.Fatalf("activations %d vs %d:\n%s", on, off, text)
	}
	if !strings.Contains(text, "P2--xP1: err") {
		t.Fatalf("early error return not drawn:\n%s", text)
	}
}

func TestSequenceBlocksBalanced(t *testing.T) {
	ep, fr := sample()
	for max := 1; max <= 40; max++ {
		text := Sequence(ep, fr, max)
		on := strings.Count(text, "->>+")
		off := strings.Count(text, "-->>-") + strings.Count(text, "--x-")
		if on != off {
			t.Fatalf("max=%d: activations %d vs %d:\n%s", max, on, off, text)
		}
		open, end := 0, 0
		for l := range strings.SplitSeq(text, "\n") {
			l = strings.TrimSpace(l)
			for _, k := range []string{"alt ", "opt ", "loop ", "par "} {
				if strings.HasPrefix(l, k) {
					open++
				}
			}
			if l == "end" {
				end++
			}
		}
		if open != end {
			t.Fatalf("max=%d: %d blocks, %d ends:\n%s", max, open, end, text)
		}
	}
}

func TestCallTree(t *testing.T) {
	_, fr := sample()
	tree := CallTree(fr)
	if !strings.Contains(tree, "SQL DB: UPDATE users") || !strings.Contains(tree, "— 500") {
		t.Fatal(tree)
	}
}

func TestReadmeCRUDMatrix(t *testing.T) {
	out := &model.Output{Module: "m", Funcs: map[model.FuncID]*model.Func{}, Endpoints: []model.Endpoint{
		{ID: "a", Method: "GET", Path: "/users", CRUD: "Read", Resource: "users"},
		{ID: "b", Method: "GET", Path: "/users/:id", CRUD: "Read", Resource: "users"},
		{ID: "c", Method: "POST", Path: "/users", CRUD: "Create", Resource: "users"},
	}}
	if !strings.Contains(Readme(out), "| users | 1 | 2 |  |  |") {
		t.Fatal(Readme(out))
	}
}

func TestComponentGraphEdgeCap(t *testing.T) {
	out := &model.Output{Funcs: map[model.FuncID]*model.Func{}}
	for i := range 400 {
		id := model.FuncID(fmt.Sprintf("f%d", i))
		out.Funcs[id] = &model.Func{ID: id, Component: fmt.Sprintf("c%d", i), Body: []model.Step{
			{Kind: model.StepCall, Call: &model.Call{Kind: model.CallSink, Sink: &model.Sink{System: fmt.Sprintf("S%d", i)}}},
		}}
	}
	g := ComponentGraph(out)
	if n := strings.Count(g, "-->"); n != maxComponentEdges {
		t.Fatalf("edges = %d", n)
	}
	if !strings.Contains(g, "100 lighter edges omitted") {
		t.Fatal("no omitted note")
	}
}
