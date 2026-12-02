package expand

import (
	"testing"

	"routeflow/internal/model"
)

func cfn(id, file string) *model.Func {
	return &model.Func{ID: model.FuncID(id), Name: id, Pos: model.Pos{File: file}}
}

func callTo(fr ...*Frame) *XStep {
	return &XStep{Step: &model.Step{Kind: model.StepCall, Call: &model.Call{Kind: model.CallModule}}, Callees: fr}
}

func sinkStep(op string) *XStep {
	return &XStep{Step: &model.Step{Kind: model.StepCall, Call: &model.Call{Kind: model.CallSink, Sink: &model.Sink{Kind: "db", System: "GORM", Op: op}}}}
}

func TestCompact(t *testing.T) {
	repo := &Frame{Func: cfn("repo.Get", "repo.go"), Steps: []*XStep{sinkStep("First")}}
	helper := &Frame{Func: cfn("util.String", "util.go")}                           // no I/O: dropped
	pb := &Frame{Func: cfn("pb.Get", "x.pb.go"), Steps: []*XStep{sinkStep("Find")}} // generated: folded
	lit := &Frame{Func: cfn("h.Handle$1", "h.go"), Steps: []*XStep{callTo(repo)}}   // closure: folded
	root := &Frame{Func: cfn("h.Handle", "h.go"), Steps: []*XStep{
		callTo(repo), callTo(helper), callTo(pb), callTo(lit),
		{Step: &model.Step{Kind: model.StepIf}, Then: []*XStep{callTo(repo)}},
	}}
	n := Compact(root)
	if len(n.Children) != 1 || n.Children[0].Func.ID != "repo.Get" {
		t.Fatalf("children = %+v", n.Children)
	}
	if c := n.Children[0]; c.Count != 3 || c.Cond {
		t.Fatalf("repo count=%d cond=%v, want 3 merged, unconditional", c.Count, c.Cond)
	}
	if len(n.Sinks) != 1 || n.Sinks[0].Op != "Find" {
		t.Fatalf("sinks = %+v, want folded pb Find", n.Sinks)
	}
}

func TestLinkRPC(t *testing.T) {
	sums := map[string]*SumNode{
		"sub": {Func: "c.Handle", Sinks: []CSink{{Kind: "rpc", System: "gRPC", Op: "/svc.A/Get"}}},
		"a":   {Func: "a.Get", Sinks: []CSink{{Kind: "rpc", System: "gRPC", Op: "/svc.B/Put"}}},
		"b":   {Func: "b.Put", Sinks: []CSink{{Kind: "rpc", System: "gRPC", Op: "/svc.A/Get"}}},
	}
	// The same method served over Connect must not be picked for a gRPC client.
	served := map[string]string{"gRPC /svc.A/Get": "a", "gRPC /svc.B/Put": "b", "Connect /svc.A/Get": "a2"}
	got := LinkRPC(sums, served, "sub")
	if len(got.Children) != 1 || got.Children[0].Via != "a" || got.Children[0].Func != "a.Get" {
		t.Fatalf("sub: %+v", got.Children)
	}
	if len(got.Children[0].Children) != 0 {
		t.Error("inlined tree must not be expanded again")
	}
	if len(sums["sub"].Children) != 0 {
		t.Error("LinkRPC mutated its input")
	}
	// A handler the call graph already reached is tagged, not added twice.
	sums["sub2"] = &SumNode{Func: "c.Other", Sinks: []CSink{{Kind: "rpc", System: "gRPC", Op: "/svc.A/Get"}}, Children: []*SumNode{{Func: "a.Get"}}}
	if g := LinkRPC(sums, served, "sub2"); len(g.Children) != 1 || g.Children[0].Via != "a" {
		t.Errorf("sub2: %+v", g.Children)
	}
	// a -> b -> a: one level each, no loop.
	if a := LinkRPC(sums, served, "a"); len(a.Children) != 1 || a.Children[0].Via != "b" {
		t.Errorf("a: %+v", a.Children)
	}
}
