package load

import (
	"fmt"
	"go/ast"
	"go/types"

	"routeflow/internal/model"
)

// FuncNode is one func declaration or func literal in the main module.
type FuncNode struct {
	ID     model.FuncID
	Decl   *ast.FuncDecl
	Lit    *ast.FuncLit
	Obj    *types.Func
	Sig    *types.Signature
	Pkg    *Package
	Parent model.FuncID
}

// Body returns the func body (nil for external decls).
func (n *FuncNode) Body() *ast.BlockStmt {
	if n.Lit != nil {
		return n.Lit.Body
	}
	return n.Decl.Body
}

// Type returns the func type syntax.
func (n *FuncNode) Type() *ast.FuncType {
	if n.Lit != nil {
		return n.Lit.Type
	}
	return n.Decl.Type
}

// FuncIDOf returns the stable ID of a declared func or method.
func FuncIDOf(fn *types.Func) model.FuncID {
	fn = fn.Origin()
	pkg := ""
	if fn.Pkg() != nil {
		pkg = fn.Pkg().Path()
	}
	sig := fn.Type().(*types.Signature)
	if sig.Recv() == nil {
		return model.FuncID(pkg + "." + fn.Name())
	}
	t := sig.Recv().Type()
	ptr := false
	if pt, ok := t.(*types.Pointer); ok {
		t, ptr = pt.Elem(), true
	}
	name := types.TypeString(t, func(*types.Package) string { return "" })
	if n, ok := t.(*types.Named); ok {
		name = n.Obj().Name()
	}
	if ptr {
		return model.FuncID(fmt.Sprintf("%s.(*%s).%s", pkg, name, fn.Name()))
	}
	return model.FuncID(fmt.Sprintf("%s.%s.%s", pkg, name, fn.Name()))
}

func (p *Program) index() {
	p.Funcs = map[model.FuncID]*FuncNode{}
	p.byObj = map[*types.Func]*FuncNode{}
	p.byLit = map[*ast.FuncLit]*FuncNode{}
	for _, pkg := range p.Pkgs {
		initCount, initLits := 0, 0
		for _, f := range pkg.Files {
			for _, d := range f.Decls {
				switch d := d.(type) {
				case *ast.FuncDecl:
					obj, _ := pkg.Info.Defs[d.Name].(*types.Func)
					if obj == nil {
						continue
					}
					n := &FuncNode{ID: FuncIDOf(obj), Decl: d, Obj: obj, Sig: obj.Type().(*types.Signature), Pkg: pkg}
					if d.Name.Name == "init" && obj.Type().(*types.Signature).Recv() == nil {
						initCount++
						if initCount > 1 {
							n.ID = model.FuncID(fmt.Sprintf("%s#%d", n.ID, initCount))
						}
					}
					p.add(n)
					if d.Body != nil {
						p.indexLits(pkg, d.Body, n.ID, new(int))
					}
				case *ast.GenDecl:
					p.indexLits(pkg, d, model.FuncID(pkg.Path+".init"), &initLits)
				}
			}
		}
	}
}

func (p *Program) add(n *FuncNode) {
	p.Funcs[n.ID] = n
	if n.Obj != nil {
		p.byObj[n.Obj] = n
	}
	if n.Lit != nil {
		p.byLit[n.Lit] = n
	}
}

// indexLits numbers func literals in source order; nested literals use the nearest literal as parent.
// ponytail: package-level literals share one counter per package under "pkg.init".
func (p *Program) indexLits(pkg *Package, root ast.Node, parent model.FuncID, counter *int) {
	ast.Inspect(root, func(x ast.Node) bool {
		lit, ok := x.(*ast.FuncLit)
		if !ok {
			return true
		}
		*counter++
		n := &FuncNode{ID: model.FuncID(fmt.Sprintf("%s$%d", parent, *counter)), Lit: lit, Pkg: pkg, Parent: parent}
		if tv, ok := pkg.Info.Types[lit]; ok {
			n.Sig, _ = tv.Type.(*types.Signature)
		}
		p.add(n)
		p.indexLits(pkg, lit.Body, n.ID, new(int))
		return false
	})
}

// FuncOf returns the node of a main-module func, or nil.
func (p *Program) FuncOf(fn *types.Func) *FuncNode {
	if fn == nil {
		return nil
	}
	return p.byObj[fn.Origin()]
}

// LitNode returns the node of a func literal.
func (p *Program) LitNode(lit *ast.FuncLit) *FuncNode { return p.byLit[lit] }

// InModule reports whether pkg belongs to the main module.
func (p *Program) InModule(pkg *types.Package) bool {
	return pkg != nil && p.ByPath[pkg.Path()] != nil
}
