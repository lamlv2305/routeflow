package expand

import (
	"fmt"
	"net/http"
	"sort"
	"strings"

	"routeflow/internal/model"
)

// Walk visits every XStep of a frame tree, including callee and after frames.
func Walk(f *Frame, fn func(*XStep)) {
	if f == nil {
		return
	}
	walkSteps(f.Steps, fn)
}

func walkSteps(steps []*XStep, fn func(*XStep)) {
	for _, x := range steps {
		fn(x)
		walkSteps(x.Then, fn)
		walkSteps(x.Else, fn)
		walkSteps(x.Body, fn)
		for _, c := range x.Cases {
			walkSteps(c.Body, fn)
		}
		for _, c := range x.Callees {
			walkSteps(c.Steps, fn)
		}
		for _, c := range x.After {
			walkSteps(c.Steps, fn)
		}
	}
}

// MethodName returns "JSON" for "c.JSON(200, x)".
func MethodName(text string) string {
	if i := strings.IndexByte(text, '('); i >= 0 {
		text = text[:i]
	}
	if i := strings.LastIndexByte(text, '.'); i >= 0 {
		text = text[i+1:]
	}
	return text
}

// ResponseLabel is "200 OK · JSON" for non-errors and "404" for errors.
func ResponseLabel(status int, text string) string {
	if status >= 400 {
		return fmt.Sprint(status)
	}
	return fmt.Sprintf("%d %s · %s", status, http.StatusText(status), MethodName(text))
}

// Publishes lists the topics published to, in first-seen order. "?" stands for a topic
// that could not be resolved.
func Publishes(f *Frame) []string {
	var out []string
	seen := map[string]bool{}
	Walk(f, func(x *XStep) {
		c := x.Step.Call
		if c == nil || c.Kind != model.CallSink || !c.Sink.IsPublish() {
			return
		}
		t := x.Topic
		if t == "" {
			t = "?"
		}
		if !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	})
	return out
}

// Summarize lists the external systems touched and the responses sent.
func Summarize(f *Frame) (touches []model.Touch, resps []model.Response) {
	seenT := map[model.Touch]bool{}
	seenR := map[string]bool{}
	Walk(f, func(x *XStep) {
		c := x.Step.Call
		if c == nil {
			return
		}
		switch {
		case c.Kind == model.CallSink && c.Sink != nil:
			t := model.Touch{Kind: c.Sink.Kind, System: c.Sink.System, Op: c.Sink.Op}
			if !seenT[t] {
				seenT[t] = true
				touches = append(touches, t)
			}
		case c.Kind == model.CallResponse && c.Code != "":
			if !seenR[c.Code] {
				seenR[c.Code] = true
				resps = append(resps, model.Response{Label: c.Code, IsErr: c.Code != "OK"})
			}
		case c.Kind == model.CallResponse && x.Status > 0:
			key := fmt.Sprint(x.Status)
			if !seenR[key] {
				seenR[key] = true
				resps = append(resps, model.Response{Status: x.Status, Label: ResponseLabel(x.Status, c.Text), IsErr: x.Status >= 400})
			}
		}
	})
	sort.SliceStable(resps, func(i, j int) bool {
		a, b := resps[i], resps[j]
		if a.IsErr != b.IsErr {
			return a.IsErr
		}
		return a.Status < b.Status
	})
	return touches, resps
}

// ReachPublishes adds constant topics published anywhere reachable from root, ignoring the
// flow budget. Param-bound topics need a call path, so only Publishes finds those.
func ReachPublishes(funcs map[model.FuncID]*model.Func, root model.FuncID, have []string) []string {
	out := append([]string(nil), have...)
	seenT := map[string]bool{}
	for _, t := range have {
		seenT[t] = true
	}
	seen := map[model.FuncID]bool{}
	var visit func(id model.FuncID)
	var steps func([]model.Step)
	steps = func(ss []model.Step) {
		for i := range ss {
			s := &ss[i]
			if c := s.Call; c != nil {
				if c.Kind == model.CallSink && c.Sink.IsPublish() && c.Sink.Topic != "" && !seenT[c.Sink.Topic] {
					seenT[c.Sink.Topic] = true
					out = append(out, c.Sink.Topic)
				}
				visit(c.Callee)
				for _, t := range c.Targets {
					visit(t.Func)
				}
				for _, a := range c.Closures {
					visit(a.Func)
				}
			}
			steps(s.Then)
			steps(s.Else)
			steps(s.Body)
			for _, cs := range s.Cases {
				steps(cs.Body)
			}
		}
	}
	visit = func(id model.FuncID) {
		if seen[id] || funcs[id] == nil {
			return
		}
		seen[id] = true
		steps(funcs[id].Body)
	}
	visit(root)
	return out
}
