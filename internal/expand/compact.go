package expand

import (
	"strings"

	"routeflow/internal/model"
)

// CNode is one function in the summary tree. Only functions that reach I/O or a
// response survive; closures fold into the function that wrote them.
type CNode struct {
	Func      *model.Func
	Call      string // call text at the first call site
	Count     int    // call sites merged into this node
	Cond      bool   // first call site sits inside an if/switch/loop
	Alt       bool   // one of several interface implementations
	Sinks     []CSink
	Responses []CResp
	Errors    bool // has an error exit
	Children  []*CNode
}

type CSink struct {
	Kind   string `json:"kind"`
	System string `json:"sys"`
	Op     string `json:"op"`
	Topic  string `json:"topic,omitempty"`
	Count  int    `json:"n"`
}

type CResp struct {
	Status int
	Label  string
	IsErr  bool
}

// Compact turns an expanded endpoint into its summary tree.
func Compact(fr *Frame) *CNode {
	if fr == nil {
		return nil
	}
	n := &CNode{Func: fr.Func, Count: 1}
	n.steps(fr.Steps, false)
	return n
}

func (n *CNode) empty() bool {
	return len(n.Sinks) == 0 && len(n.Responses) == 0 && len(n.Children) == 0
}

// generated reports code we never want as a box of its own (protobuf, mocks of transport).
func generated(f *model.Func) bool {
	return strings.HasSuffix(f.Pos.File, ".pb.go") || strings.HasSuffix(f.Pos.File, "_grpc.pb.go") ||
		strings.HasSuffix(f.Pos.File, ".connect.go") || strings.HasSuffix(f.Pos.File, ".gen.go")
}

func isClosure(f *model.Func) bool { return strings.Contains(string(f.ID), "$") }

func (n *CNode) steps(steps []*XStep, cond bool) {
	for _, x := range steps {
		s := x.Step
		if s.Kind == model.StepReturn && s.IsErr {
			n.Errors = true
		}
		if c := s.Call; c != nil {
			switch {
			case c.Kind == model.CallSink && c.Sink != nil:
				n.addSink(CSink{Kind: c.Sink.Kind, System: c.Sink.System, Op: c.Sink.Op, Topic: x.Topic, Count: 1})
			case c.Kind == model.CallResponse:
				if r, ok := respOf(x); ok {
					n.addResp(r)
				}
			}
			alt := len(x.Callees) > 1
			for _, fr := range append(append([]*Frame{}, x.Callees...), x.After...) {
				child := &CNode{Func: fr.Func, Call: c.Text, Count: 1, Cond: cond, Alt: alt}
				child.steps(fr.Steps, false)
				n.adopt(child)
			}
		}
		inner := cond || s.Kind == model.StepIf || s.Kind == model.StepSwitch || s.Kind == model.StepLoop
		n.steps(x.Then, inner)
		n.steps(x.Else, inner)
		n.steps(x.Body, inner)
		for _, cs := range x.Cases {
			n.steps(cs.Body, inner)
		}
	}
}

// adopt keeps child if it reaches anything, folding closures and generated code into n.
func (n *CNode) adopt(child *CNode) {
	if child.empty() {
		return
	}
	if isClosure(child.Func) || generated(child.Func) {
		for _, s := range child.Sinks {
			n.addSink(s)
		}
		for _, r := range child.Responses {
			n.addResp(r)
		}
		n.Errors = n.Errors || child.Errors
		for _, c := range child.Children {
			n.adopt(c)
		}
		return
	}
	for _, c := range n.Children {
		if c.Func.ID == child.Func.ID {
			c.Count += child.Count
			c.Cond = c.Cond && child.Cond
			return
		}
	}
	n.Children = append(n.Children, child)
}

func (n *CNode) addSink(s CSink) {
	for i := range n.Sinks {
		if n.Sinks[i].System == s.System && n.Sinks[i].Op == s.Op && n.Sinks[i].Topic == s.Topic {
			n.Sinks[i].Count += s.Count
			return
		}
	}
	n.Sinks = append(n.Sinks, s)
}

func (n *CNode) addResp(r CResp) {
	for _, x := range n.Responses {
		if x.Label == r.Label {
			return
		}
	}
	n.Responses = append(n.Responses, r)
}

func respOf(x *XStep) (CResp, bool) {
	c := x.Step.Call
	if c.Code != "" {
		return CResp{Label: c.Code, IsErr: c.Code != "OK"}, true
	}
	if x.Status > 0 {
		return CResp{Status: x.Status, Label: ResponseLabel(x.Status, c.Text), IsErr: x.Status >= 400}, true
	}
	return CResp{}, false
}

// Size counts function nodes plus sink nodes.
func (n *CNode) Size() int {
	if n == nil {
		return 0
	}
	s := 1 + len(n.Sinks)
	for _, c := range n.Children {
		s += c.Size()
	}
	return s
}

// SumNode is the JSON form of a CNode for the HTML viewer. Names, layer and file
// come from Output.Funcs[Func].
type SumNode struct {
	Func     model.FuncID `json:"f"`
	Count    int          `json:"n,omitempty"`
	Cond     bool         `json:"c,omitempty"`
	Alt      bool         `json:"a,omitempty"`
	Errors   bool         `json:"e,omitempty"`
	Sinks    []CSink      `json:"s,omitempty"`
	Children []*SumNode   `json:"k,omitempty"`
	Via      string       `json:"via,omitempty"` // endpoint ID this subtree was inlined from (an RPC served in the module)
}

// LinkRPC copies sums[id] and inlines each in-module RPC it calls under the caller.
// served is keyed by "System /pkg.Svc/Method" (System as the client sink names it: gRPC, Connect).
// One level deep and once per RPC, so service call cycles cannot loop.
func LinkRPC(sums map[string]*SumNode, served map[string]string, id string) *SumNode {
	done := map[string]bool{}
	var link func(n *SumNode) *SumNode
	link = func(n *SumNode) *SumNode {
		if n == nil {
			return nil
		}
		c := *n
		c.Children = nil
		for _, k := range n.Children {
			c.Children = append(c.Children, link(k))
		}
		for _, sk := range n.Sinks {
			to, ok := served[sk.System+" "+sk.Op]
			if sk.Kind != "rpc" || !ok || to == id || sums[to] == nil || done[to] {
				continue
			}
			done[to] = true
			if k := childOf(c.Children, sums[to].Func); k != nil { // the call graph already reached the handler
				k.Via = to
				continue
			}
			in := cloneSum(sums[to])
			in.Via = to
			c.Children = append(c.Children, in)
		}
		return &c
	}
	return link(sums[id])
}

func childOf(ks []*SumNode, f model.FuncID) *SumNode {
	for _, k := range ks {
		if k.Func == f && k.Via == "" {
			return k
		}
	}
	return nil
}

func cloneSum(n *SumNode) *SumNode {
	c := *n
	c.Children = nil
	for _, k := range n.Children {
		c.Children = append(c.Children, cloneSum(k))
	}
	return &c
}

// JSON converts the tree; nil stays nil.
func (n *CNode) JSON() *SumNode {
	if n == nil {
		return nil
	}
	s := &SumNode{Func: n.Func.ID, Cond: n.Cond, Alt: n.Alt, Errors: n.Errors, Sinks: n.Sinks}
	if n.Count > 1 {
		s.Count = n.Count
	}
	for _, c := range n.Children {
		s.Children = append(s.Children, c.JSON())
	}
	return s
}
