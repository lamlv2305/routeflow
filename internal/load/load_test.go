package load

import (
	"go/ast"
	"go/types"
	"strings"
	"testing"
)

func loadShop(t *testing.T) *Program {
	t.Helper()
	p, err := Load("../../testdata/shop", []string{"./..."}, "")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoadShop(t *testing.T) {
	p := loadShop(t)
	if len(p.Warnings) != 0 {
		t.Fatalf("warnings: %v", p.Warnings)
	}
	if p.Module != "shop" {
		t.Fatalf("module = %q", p.Module)
	}
	if p.ByPath["shop/internal/user"] == nil {
		t.Fatal("user package missing")
	}
}

func TestSharedIdentity(t *testing.T) {
	p := loadShop(t)
	want := p.ByPath["shop/internal/user"].Types.Scope().Lookup("User")
	api := p.ByPath["shop/internal/user/httpapi"]
	found := false
	for id, obj := range api.Info.Uses {
		if id.Name == "User" {
			found = true
			if obj != want {
				t.Fatal("user.User from httpapi is a different object")
			}
		}
	}
	if !found {
		t.Fatal("no use of User in httpapi")
	}
}

func TestLoadBrokenPackage(t *testing.T) {
	p, err := Load("../../testdata/broken", []string{"./..."}, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Warnings) == 0 {
		t.Fatal("want warnings")
	}
	pkg := p.ByPath["broken/a"]
	if pkg == nil {
		t.Fatal("broken/a missing")
	}
	if _, ok := pkg.Types.Scope().Lookup("Good").(*types.Func); !ok {
		t.Fatal("Good not defined")
	}
}

func TestWarningsRelative(t *testing.T) {
	p, err := Load("../../testdata/broken", nil, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range p.Warnings {
		if !strings.HasPrefix(w, "a/a.go:") {
			t.Fatalf("warning not relative: %q", w)
		}
	}
}

func TestRelPos(t *testing.T) {
	p := loadShop(t)
	obj := p.ByPath["shop/internal/user"].Types.Scope().Lookup("User")
	got := p.RelPos(obj.Pos())
	if got.File != "internal/user/user.go" || got.Line != 5 {
		t.Fatalf("RelPos = %+v", got)
	}
}

func TestFuncIDLiteral(t *testing.T) {
	p := loadShop(t)
	n := p.Funcs["shop/cmd/api.RequestID$1"]
	if n == nil || n.Lit == nil || n.Parent != "shop/cmd/api.RequestID" {
		t.Fatalf("literal node = %+v", n)
	}
	var lit *ast.FuncLit
	ast.Inspect(p.ByPath["shop/cmd/api"].Files[0], func(x ast.Node) bool {
		if l, ok := x.(*ast.FuncLit); ok && lit == nil {
			lit = l
		}
		return true
	})
	if p.LitNode(lit) != n {
		t.Fatal("LitNode mismatch")
	}
}

func TestFuncIDStable(t *testing.T) {
	a, b := loadShop(t), loadShop(t)
	if len(a.Funcs) != len(b.Funcs) {
		t.Fatal("func count differs")
	}
	for id := range a.Funcs {
		if b.Funcs[id] == nil {
			t.Fatalf("%s missing in second load", id)
		}
	}
}
