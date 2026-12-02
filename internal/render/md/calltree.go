package md

import (
	"fmt"
	"strings"

	"routeflow/internal/expand"
	"routeflow/internal/model"
)

// tree builds the call tree text and, for each line, the func the line belongs to
// (the func itself for title lines, the enclosing func for call and branch lines).
type tree struct {
	b   strings.Builder
	ids []model.FuncID
}

func (t *tree) line(id model.FuncID, format string, args ...any) {
	fmt.Fprintf(&t.b, format+"\n", args...)
	t.ids = append(t.ids, id)
}

// CallTree renders the expanded calls as a nested Markdown list.
func CallTree(fr *expand.Frame) string {
	s, _ := CallTreeFuncs(fr)
	return s
}

// CallTreeFuncs is CallTree plus one FuncID per output line, for the HTML viewer.
func CallTreeFuncs(fr *expand.Frame) (string, []model.FuncID) {
	if fr == nil {
		return "", nil
	}
	var t tree
	t.line(fr.Func.ID, "- `%s`", title(fr.Func))
	t.steps(fr.Func.ID, fr.Steps, 1)
	return t.b.String(), t.ids
}

func (t *tree) steps(cur model.FuncID, steps []*expand.XStep, depth int) {
	for _, x := range steps {
		ind := strings.Repeat("  ", depth)
		s := x.Step
		if x.Note == expand.NoteBudget {
			t.line(cur, "%s- … budget reached", ind)
			continue
		}
		switch s.Kind {
		case model.StepCall:
			c := s.Call
			line := fmt.Sprintf("%s- `%s`", ind, strings.ReplaceAll(c.Text, "`", "'"))
			switch {
			case c.Kind == model.CallSink:
				line += fmt.Sprintf(" — %s: %s", c.Sink.System, c.Sink.Op)
			case c.Kind == model.CallResponse && x.Status > 0:
				line += fmt.Sprintf(" — %d", x.Status)
			case x.Note == expand.NoteRecursive:
				line += " ↻"
			case x.Note == expand.NoteDepth:
				line += " …"
			case x.Note == expand.NoteDynamic:
				line += " (dynamic)"
			}
			t.line(cur, "%s", line)
			for _, d := range x.Decor {
				t.line(d.ID, "%s  - `%s` (decorator)", ind, title(d))
			}
			for _, c := range x.Callees {
				t.line(c.Func.ID, "%s  - `%s`", ind, title(c.Func))
				t.steps(c.Func.ID, c.Steps, depth+2)
			}
			for _, a := range x.After {
				t.line(a.Func.ID, "%s  - runs `%s`", ind, title(a.Func))
				t.steps(a.Func.ID, a.Steps, depth+2)
			}
		case model.StepIf, model.StepLoop, model.StepSwitch, model.StepGo, model.StepDefer:
			label := s.Cond
			if label == "" {
				label = string(s.Kind)
			}
			t.line(cur, "%s- *%s* `%s`", ind, s.Kind, strings.ReplaceAll(label, "`", "'"))
			t.steps(cur, x.Then, depth+1)
			if len(x.Else) > 0 {
				t.line(cur, "%s- *else*", ind)
				t.steps(cur, x.Else, depth+1)
			}
			t.steps(cur, x.Body, depth+1)
			for _, c := range x.Cases {
				t.line(cur, "%s  - *case* `%s`", ind, strings.ReplaceAll(c.Label, "`", "'"))
				t.steps(cur, c.Body, depth+2)
			}
		case model.StepReturn:
			if s.IsErr {
				t.line(cur, "%s- return `%s` (error)", ind, s.Values)
			}
		}
	}
}
