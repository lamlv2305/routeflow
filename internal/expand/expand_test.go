package expand

import (
	"fmt"
	"reflect"
	"testing"

	"routeflow/internal/model"
)

func call(kind model.CallKind, callee model.FuncID) model.Step {
	return model.Step{Kind: model.StepCall, Call: &model.Call{Kind: kind, Callee: callee, Text: string(callee) + "()"}}
}

func fn(id model.FuncID, body ...model.Step) *model.Func {
	return &model.Func{ID: id, Name: string(id), Body: body}
}

func output(fs ...*model.Func) *model.Output {
	out := &model.Output{Funcs: map[model.FuncID]*model.Func{}}
	for _, f := range fs {
		out.Funcs[f.ID] = f
	}
	return out
}

func sink() model.Step {
	return model.Step{Kind: model.StepCall, Call: &model.Call{Kind: model.CallSink, Sink: &model.Sink{Kind: "db", System: "SQL DB", Op: "Exec"}}}
}

func count(f *Frame) int {
	n := 0
	Walk(f, func(*XStep) { n++ })
	return n
}

func TestExpandModule(t *testing.T) {
	out := output(fn("h", call(model.CallModule, "s")), fn("s", call(model.CallModule, "r")), fn("r", sink()))
	f := Endpoint(out, &model.Endpoint{Func: "h"}, Options{})
	if f.Steps[0].Callees[0].Func.ID != "s" || f.Steps[0].Callees[0].Steps[0].Callees[0].Func.ID != "r" {
		t.Fatal("not nested")
	}
}

func TestExpandRecursion(t *testing.T) {
	out := output(fn("a", call(model.CallModule, "b")), fn("b", call(model.CallModule, "a"), sink()))
	f := Endpoint(out, &model.Endpoint{Func: "a"}, Options{})
	if got := f.Steps[0].Callees[0].Steps[0].Note; got != NoteRecursive {
		t.Fatalf("note = %q", got)
	}
}

func TestExpandDepth(t *testing.T) {
	out := output(fn("a", call(model.CallModule, "b")), fn("b", call(model.CallModule, "c")), fn("c", sink()))
	f := Endpoint(out, &model.Endpoint{Func: "a"}, Options{Depth: 1})
	if got := f.Steps[0].Callees[0].Steps[0].Note; got != NoteDepth {
		t.Fatalf("note = %q", got)
	}
}

func TestExpandBudget(t *testing.T) {
	var body []model.Step
	for range 20 {
		body = append(body, sink())
	}
	f := Endpoint(output(fn("a", body...)), &model.Endpoint{Func: "a"}, Options{MaxNodes: 5})
	notes := 0
	Walk(f, func(x *XStep) {
		if x.Note == NoteBudget {
			notes++
		}
	})
	if notes != 1 || count(f) > 6 {
		t.Fatalf("notes=%d count=%d", notes, count(f))
	}
}

func TestExpandLeafCollapsed(t *testing.T) {
	leaf := fn("l")
	leaf.Leaf = true
	out := output(fn("a", call(model.CallModule, "l"), sink()), leaf)
	f := Endpoint(out, &model.Endpoint{Func: "a"}, Options{})
	if f.Steps[0].Note != NoteCollapsed || len(f.Steps[0].Callees) != 0 {
		t.Fatalf("%+v", f.Steps[0])
	}
	f = Endpoint(out, &model.Endpoint{Func: "a"}, Options{HideLeaf: true})
	if len(f.Steps) != 1 {
		t.Fatal("leaf not hidden")
	}
}

func TestExpandFanOut(t *testing.T) {
	st := model.Step{Kind: model.StepCall, Call: &model.Call{Kind: model.CallInterface, Targets: []model.Target{{Func: "x", Alt: true}, {Func: "y", Alt: true}}}}
	f := Endpoint(output(fn("a", st), fn("x", sink()), fn("y", sink())), &model.Endpoint{Func: "a"}, Options{})
	if len(f.Steps[0].Callees) != 2 {
		t.Fatal("want 2 callees")
	}
}

func TestExpandIsolation(t *testing.T) {
	out := output(fn("h", call(model.CallModule, "s")), fn("s", sink()))
	before := fmt.Sprintf("%#v", *out.Funcs["h"])
	a := Endpoint(out, &model.Endpoint{Func: "h"}, Options{})
	b := Endpoint(out, &model.Endpoint{Func: "h"}, Options{})
	if a.Steps[0] == b.Steps[0] {
		t.Fatal("XSteps shared between endpoints")
	}
	if !reflect.DeepEqual(before, fmt.Sprintf("%#v", *out.Funcs["h"])) {
		t.Fatal("model mutated")
	}
}

// withTx(fn) calls fn(tx); the caller passes a literal. The callback must expand to that literal.
func TestBindingWithTx(t *testing.T) {
	cb := model.Step{Kind: model.StepCall, Call: &model.Call{Kind: model.CallCallback, Param: &model.ParamRef{Func: "withTx", Index: 0}}}
	caller := model.Step{Kind: model.StepCall, Call: &model.Call{Kind: model.CallModule, Callee: "withTx",
		Closures: []model.ArgFunc{{Arg: 0, Func: "svc$1"}}}}
	out := output(fn("svc", caller), fn("withTx", cb), fn("svc$1", sink()))
	f := Endpoint(out, &model.Endpoint{Func: "svc"}, Options{})
	inner := f.Steps[0].Callees[0].Steps[0]
	if len(inner.Callees) != 1 || inner.Callees[0].Func.ID != "svc$1" {
		t.Fatalf("%+v", inner)
	}
	if len(f.Steps[0].After) != 0 {
		t.Fatal("used closure drawn after the call")
	}
}

// helper(fn) forwards its param to withTx(fn).
func TestBindingPassThrough(t *testing.T) {
	cb := model.Step{Kind: model.StepCall, Call: &model.Call{Kind: model.CallCallback, Param: &model.ParamRef{Func: "withTx", Index: 0}}}
	fwd := model.Step{Kind: model.StepCall, Call: &model.Call{Kind: model.CallModule, Callee: "withTx",
		Args: []model.ArgFact{{Arg: 0, Param: &model.ParamRef{Func: "helper", Index: 0}}}}}
	caller := model.Step{Kind: model.StepCall, Call: &model.Call{Kind: model.CallModule, Callee: "helper",
		Closures: []model.ArgFunc{{Arg: 0, Func: "svc$1"}}}}
	out := output(fn("svc", caller), fn("helper", fwd), fn("withTx", cb), fn("svc$1", sink()))
	f := Endpoint(out, &model.Endpoint{Func: "svc"}, Options{})
	inner := f.Steps[0].Callees[0].Steps[0].Callees[0].Steps[0]
	if len(inner.Callees) != 1 || inner.Callees[0].Func.ID != "svc$1" {
		t.Fatalf("%+v", inner)
	}
}

func TestUnusedClosureAfter(t *testing.T) {
	g := model.Step{Kind: model.StepCall, Call: &model.Call{Kind: model.CallClosure, Closures: []model.ArgFunc{{Arg: 0, Func: "a$1"}}}}
	f := Endpoint(output(fn("a", g), fn("a$1", sink())), &model.Endpoint{Func: "a"}, Options{})
	if len(f.Steps[0].After) != 1 {
		t.Fatal("closure not drawn after the call")
	}
}

func TestFactoryBinding(t *testing.T) {
	resp := model.Step{Kind: model.StepCall, Call: &model.Call{Kind: model.CallResponse, StatusParam: &model.ParamRef{Func: "factory", Index: 0}}}
	ep := &model.Endpoint{Func: "factory$1", Factory: "factory", Bound: []model.Binding{{Param: 0, Const: "202"}}}
	f := Endpoint(output(fn("factory$1", resp)), ep, Options{})
	if f.Steps[0].Status != 202 {
		t.Fatalf("status = %d", f.Steps[0].Status)
	}
}

func TestStatusThroughHelper(t *testing.T) {
	resp := model.Step{Kind: model.StepCall, Call: &model.Call{Kind: model.CallResponse, Text: "w.WriteHeader(code)", StatusParam: &model.ParamRef{Func: "writeJSON", Index: 1}}}
	caller := model.Step{Kind: model.StepCall, Call: &model.Call{Kind: model.CallModule, Callee: "writeJSON", Args: []model.ArgFact{{Arg: 1, Const: "201"}}}}
	f := Endpoint(output(fn("h", caller), fn("writeJSON", resp)), &model.Endpoint{Func: "h"}, Options{})
	_, resps := Summarize(f)
	if len(resps) != 1 || resps[0].Status != 201 || resps[0].Label != "201 Created · WriteHeader" {
		t.Fatalf("%+v", resps)
	}
}

func TestResponsesOrder(t *testing.T) {
	var body []model.Step
	for _, s := range []int{200, 500, 400, 404} {
		body = append(body, model.Step{Kind: model.StepCall, Call: &model.Call{Kind: model.CallResponse, Status: s, Text: "c.JSON()"}})
	}
	_, resps := Summarize(Endpoint(output(fn("h", body...)), &model.Endpoint{Func: "h"}, Options{}))
	var got []string
	for _, r := range resps {
		got = append(got, r.Label)
	}
	if fmt.Sprint(got) != "[400 404 500 200 OK · JSON]" {
		t.Fatal(got)
	}
}

func TestTouchesUnique(t *testing.T) {
	touches, _ := Summarize(Endpoint(output(fn("h", sink(), sink())), &model.Endpoint{Func: "h"}, Options{}))
	if len(touches) != 1 {
		t.Fatal(touches)
	}
}
