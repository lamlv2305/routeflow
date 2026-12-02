package flow

import (
	"go/ast"
	"go/types"
	"testing"
	"unicode"

	"routeflow/internal/load"
	"routeflow/internal/model"
)

// upperCalls keeps calls whose callee name starts with an upper-case letter.
func upperCalls(pkg *load.Package, fn *load.FuncNode, call *ast.CallExpr) *model.Call {
	name := ""
	switch f := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		name = f.Name
	case *ast.SelectorExpr:
		name = f.Sel.Name
	}
	if name == "" || !unicode.IsUpper(rune(name[0])) {
		return nil
	}
	return &model.Call{Kind: model.CallModule}
}

func build(t *testing.T, name string) *model.Func {
	t.Helper()
	p, err := load.Load("../../testdata/flowfix", nil, "")
	if err != nil {
		t.Fatal(err)
	}
	obj := p.ByPath["flowfix/f"].Types.Scope().Lookup(name).(*types.Func)
	return Build(p, p.FuncOf(obj), upperCalls)
}

func TestEvalOrder(t *testing.T) {
	f := build(t, "EvalOrder")
	if len(f.Body) != 2 || f.Body[0].Call.Text != "ToDTO(u)" || f.Body[1].Call.Text != "c.JSON(200, ToDTO(u))" {
		t.Fatalf("%+v", f.Body)
	}
}

func TestAssign(t *testing.T) {
	f := build(t, "Assign")
	if f.Body[0].Assign != "u, err" {
		t.Fatalf("%+v", f.Body[0])
	}
	if f.Body[1].Kind != model.StepIf || !f.Body[1].Then[0].IsErr {
		t.Fatalf("%+v", f.Body[1])
	}
	if last := f.Body[len(f.Body)-1]; last.Kind != model.StepReturn || last.IsErr {
		t.Fatalf("%+v", last)
	}
}

func TestIfInit(t *testing.T) {
	f := build(t, "IfInit")
	if f.Body[0].Call == nil || f.Body[0].Call.Text != "F()" {
		t.Fatalf("%+v", f.Body)
	}
	if f.Body[1].Cond != "x := F() ⇒ x == nil" {
		t.Fatalf("cond = %q", f.Body[1].Cond)
	}
}

func TestErrReturn(t *testing.T) {
	if f := build(t, "Sentinel"); !f.Body[0].IsErr {
		t.Fatal("sentinel return not IsErr")
	}
}

func TestSwitchErrorsIs(t *testing.T) {
	f := build(t, "SwitchErr")
	sw := f.Body[len(f.Body)-1]
	if sw.Kind != model.StepSwitch || len(sw.Cases) != 2 || sw.Cases[0].Label != "errors.Is(err, ErrNotFound)" {
		t.Fatalf("%+v", sw)
	}
}

func TestPruneEmptyIf(t *testing.T) {
	f := build(t, "PruneEmpty")
	if len(f.Body) != 1 || f.Body[0].Kind != model.StepReturn {
		t.Fatalf("%+v", f.Body)
	}
}

func TestGoLiteral(t *testing.T) {
	f := build(t, "GoLit")
	if f.Body[0].Kind != model.StepGo || f.Body[0].Body[0].Call.Text != "Work()" {
		t.Fatalf("%+v", f.Body)
	}
}

func TestLiteralNotWalked(t *testing.T) {
	f := build(t, "LitNotWalked")
	WalkCalls(f.Body, func(c *model.Call) {
		if c.Text == "Inner()" {
			t.Fatal("literal body walked")
		}
	})
}

func TestLeaf(t *testing.T) {
	if !build(t, "add").Leaf {
		t.Fatal("add not leaf")
	}
	if build(t, "EvalOrder").Leaf {
		t.Fatal("EvalOrder is leaf")
	}
}
