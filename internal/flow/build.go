// Package flow turns func bodies into step trees that keep only the structure that matters.
package flow

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"routeflow/internal/load"
	"routeflow/internal/model"
)

// Classifier returns the classified call, or nil to drop it.
type Classifier func(pkg *load.Package, fn *load.FuncNode, call *ast.CallExpr) *model.Call

type builder struct {
	p    *load.Program
	fn   *load.FuncNode
	info *types.Info
	cls  Classifier
	// errLast: the func's last result is error.
	errLast bool
	nres    int
}

var errorType = types.Universe.Lookup("error").Type()

// Build builds the flow model of one func.
func Build(p *load.Program, fn *load.FuncNode, cls Classifier) *model.Func {
	b := &builder{p: p, fn: fn, info: fn.Pkg.Info, cls: cls}
	out := &model.Func{ID: fn.ID, Pkg: fn.Pkg.Path}
	if fn.Sig != nil {
		res := fn.Sig.Results()
		b.nres = res.Len()
		b.errLast = res.Len() > 0 && types.Identical(res.At(res.Len()-1).Type(), errorType)
		qual := types.RelativeTo(fn.Pkg.Types)
		for v := range fn.Sig.Params().Variables() {
			out.Params = append(out.Params, model.Param{
				Name: v.Name(), Type: types.TypeString(v.Type(), qual),
				IsFunc: isFunc(v.Type()), IsInt: isInt(v.Type()),
			})
		}
		for v := range res.Variables() {
			out.Results = append(out.Results, types.TypeString(v.Type(), qual))
		}
	}
	var node ast.Node
	if fn.Lit != nil {
		node = fn.Lit
		out.Name = "func literal"
	} else {
		node = fn.Decl
		out.Name = fn.Decl.Name.Name
		if fn.Decl.Recv != nil && len(fn.Decl.Recv.List) > 0 {
			recvT := fn.Decl.Recv.List[0].Type
			ptr := false
			if s, ok := recvT.(*ast.StarExpr); ok {
				recvT, ptr = s.X, true
			}
			if ix, ok := recvT.(*ast.IndexExpr); ok {
				recvT = ix.X
			} else if ix, ok := recvT.(*ast.IndexListExpr); ok {
				recvT = ix.X
			}
			out.Recv = types.ExprString(recvT)
			if ptr {
				out.Name = "(*" + out.Recv + ")." + out.Name
			} else {
				out.Name = out.Recv + "." + out.Name
			}
		}
	}
	out.Pos = p.RelPos(node.Pos())
	out.EndLine = p.Fset.Position(node.End()).Line
	if body := fn.Body(); body != nil {
		out.Body = b.block(body.List)
	}
	out.Leaf = isLeaf(out.Body)
	return out
}

func isFunc(t types.Type) bool {
	_, ok := t.Underlying().(*types.Signature)
	return ok
}

func isInt(t types.Type) bool {
	bt, ok := t.Underlying().(*types.Basic)
	return ok && bt.Info()&types.IsInteger != 0
}

func isLeaf(steps []model.Step) bool {
	for _, s := range steps {
		if s.Kind == model.StepCall || s.IsErr {
			return false
		}
		if !isLeaf(s.Then) || !isLeaf(s.Else) || !isLeaf(s.Body) {
			return false
		}
		for _, c := range s.Cases {
			if !isLeaf(c.Body) {
				return false
			}
		}
	}
	return true
}

func (b *builder) pos(n ast.Node) model.Pos { return b.p.RelPos(n.Pos()) }

func (b *builder) block(stmts []ast.Stmt) []model.Step {
	var out []model.Step
	for _, s := range stmts {
		out = append(out, b.stmt(s)...)
	}
	return out
}

func (b *builder) stmt(s ast.Stmt) []model.Step {
	switch s := s.(type) {
	case *ast.ExprStmt:
		return b.calls(s.X, "")
	case *ast.AssignStmt:
		var out []model.Step
		lhs := exprList(s.Lhs)
		for _, r := range s.Rhs {
			assign := ""
			if len(s.Rhs) == 1 {
				assign = lhs
			}
			out = append(out, b.calls(r, assign)...)
		}
		return out
	case *ast.DeclStmt:
		var out []model.Step
		if gd, ok := s.Decl.(*ast.GenDecl); ok {
			for _, spec := range gd.Specs {
				if vs, ok := spec.(*ast.ValueSpec); ok {
					names := make([]string, len(vs.Names))
					for i, n := range vs.Names {
						names[i] = n.Name
					}
					for _, v := range vs.Values {
						assign := ""
						if len(vs.Values) == 1 {
							assign = strings.Join(names, ", ")
						}
						out = append(out, b.calls(v, assign)...)
					}
				}
			}
		}
		return out
	case *ast.BlockStmt:
		return b.block(s.List)
	case *ast.LabeledStmt:
		return b.stmt(s.Stmt)
	case *ast.SendStmt:
		return append(b.calls(s.Chan, ""), b.calls(s.Value, "")...)
	case *ast.IncDecStmt:
		return b.calls(s.X, "")
	case *ast.IfStmt:
		return b.ifStmt(s)
	case *ast.SwitchStmt:
		var pre []model.Step
		if s.Init != nil {
			pre = b.stmt(s.Init)
		}
		cond := ""
		if s.Tag != nil {
			pre = append(pre, b.calls(s.Tag, "")...)
			cond = Text(s.Tag)
		}
		return append(pre, b.cases(model.Step{Kind: model.StepSwitch, Pos: b.pos(s), Cond: cond}, s.Body)...)
	case *ast.TypeSwitchStmt:
		var pre []model.Step
		if s.Init != nil {
			pre = b.stmt(s.Init)
		}
		cond := ""
		switch a := s.Assign.(type) {
		case *ast.AssignStmt:
			cond = exprList(a.Lhs) + " := " + exprList(a.Rhs)
			pre = append(pre, b.calls(a.Rhs[0], "")...)
		case *ast.ExprStmt:
			cond = Text(a.X)
			pre = append(pre, b.calls(a.X, "")...)
		}
		return append(pre, b.cases(model.Step{Kind: model.StepSwitch, Pos: b.pos(s), Cond: cond}, s.Body)...)
	case *ast.SelectStmt:
		st := model.Step{Kind: model.StepSwitch, Pos: b.pos(s), Cond: "select"}
		for _, c := range s.Body.List {
			cc := c.(*ast.CommClause)
			label := "default"
			if cc.Comm != nil {
				label = stmtText(cc.Comm)
			}
			st.Cases = append(st.Cases, model.Case{Label: label, Body: b.block(cc.Body)})
		}
		return keep(st)
	case *ast.ForStmt:
		var pre []model.Step
		if s.Init != nil {
			pre = b.stmt(s.Init)
		}
		cond := "for"
		if s.Cond != nil {
			cond = Text(s.Cond)
		}
		body := b.block(s.Body.List)
		if s.Post != nil {
			body = append(body, b.stmt(s.Post)...)
		}
		return append(pre, keep(model.Step{Kind: model.StepLoop, Pos: b.pos(s), Cond: cond, Body: body})...)
	case *ast.RangeStmt:
		pre := b.calls(s.X, "")
		st := model.Step{Kind: model.StepLoop, Pos: b.pos(s), Cond: "range " + Text(s.X), Body: b.block(s.Body.List)}
		return append(pre, keep(st)...)
	case *ast.ReturnStmt:
		var out []model.Step
		for _, r := range s.Results {
			out = append(out, b.calls(r, "")...)
		}
		st := model.Step{Kind: model.StepReturn, Pos: b.pos(s), Values: exprList(s.Results)}
		if b.errLast && len(s.Results) == b.nres && len(s.Results) > 0 {
			st.IsErr = isErrExpr(b.info, s.Results[len(s.Results)-1])
		}
		return append(out, st)
	case *ast.GoStmt:
		return b.goDefer(model.StepGo, s.Call, s)
	case *ast.DeferStmt:
		return b.goDefer(model.StepDefer, s.Call, s)
	}
	return nil
}

func (b *builder) goDefer(kind model.StepKind, call *ast.CallExpr, s ast.Stmt) []model.Step {
	var body []model.Step
	if lit, ok := ast.Unparen(call.Fun).(*ast.FuncLit); ok {
		for _, a := range call.Args {
			body = append(body, b.calls(a, "")...)
		}
		body = append(body, b.block(lit.Body.List)...)
	} else {
		body = b.calls(call, "")
	}
	return keep(model.Step{Kind: kind, Pos: b.pos(s), Body: body})
}

func (b *builder) ifStmt(s *ast.IfStmt) []model.Step {
	var pre []model.Step
	cond := Text(s.Cond)
	if s.Init != nil {
		pre = b.stmt(s.Init)
		cond = stmtText(s.Init) + " ⇒ " + cond
	}
	pre = append(pre, b.calls(s.Cond, "")...)
	st := model.Step{Kind: model.StepIf, Pos: b.pos(s), Cond: cond, Then: b.block(s.Body.List)}
	if s.Else != nil {
		st.Else = b.stmt(s.Else)
	}
	return append(pre, keep(st)...)
}

func (b *builder) cases(st model.Step, body *ast.BlockStmt) []model.Step {
	for _, c := range body.List {
		cc := c.(*ast.CaseClause)
		label := "default"
		if cc.List != nil {
			label = exprList(cc.List)
		}
		st.Cases = append(st.Cases, model.Case{Label: label, Body: b.block(cc.Body)})
	}
	return keep(st)
}

// keep drops control blocks that contain nothing interesting.
func keep(st model.Step) []model.Step {
	if len(st.Then) > 0 || len(st.Else) > 0 || len(st.Body) > 0 {
		return []model.Step{st}
	}
	for _, c := range st.Cases {
		if len(c.Body) > 0 {
			return []model.Step{st}
		}
	}
	return nil
}

// calls returns the interesting calls in e in evaluation order (inner calls first).
// The outermost call gets assign. Func literal bodies are not walked.
func (b *builder) calls(e ast.Expr, assign string) []model.Step {
	var out []model.Step
	top := ast.Unparen(e)
	var visit func(n ast.Node)
	visit = func(n ast.Node) {
		if n == nil {
			return
		}
		switch x := n.(type) {
		case *ast.FuncLit:
			return
		case *ast.CallExpr:
			visit(x.Fun)
			for _, a := range x.Args {
				visit(a)
			}
			if id, ok := ast.Unparen(x.Fun).(*ast.Ident); ok {
				if bi, ok := b.info.Uses[id].(*types.Builtin); ok {
					if bi.Name() == "panic" {
						out = append(out, model.Step{Kind: model.StepPanic, Pos: b.pos(x), Values: exprList(x.Args)})
					}
					return
				}
			}
			if tv, ok := b.info.Types[x.Fun]; ok && tv.IsType() {
				return // conversion
			}
			c := b.cls(b.fn.Pkg, b.fn, x)
			if c == nil {
				return
			}
			if c.Text == "" {
				c.Text = Text(x)
			}
			st := model.Step{Kind: model.StepCall, Pos: b.pos(x), Call: c}
			if ast.Node(x) == top {
				st.Assign = assign
			}
			out = append(out, st)
			return
		}
		ast.Inspect(n, func(c ast.Node) bool {
			if c == n {
				return true
			}
			switch c.(type) {
			case *ast.CallExpr, *ast.FuncLit:
				visit(c)
				return false
			}
			return true
		})
	}
	visit(e)
	return out
}

// isErrExpr: an err var, a sentinel, errors.New / fmt.Errorf, an *Error ctor or literal.
// A call to another func that returns error is not counted: it may well return nil.
func isErrExpr(info *types.Info, e ast.Expr) bool {
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident:
		return x.Name != "nil"
	case *ast.SelectorExpr, *ast.UnaryExpr, *ast.CompositeLit:
		return true
	case *ast.CallExpr:
		name := ""
		switch f := ast.Unparen(x.Fun).(type) {
		case *ast.Ident:
			name = f.Name
		case *ast.SelectorExpr:
			name = types.ExprString(f)
		}
		return name == "errors.New" || name == "fmt.Errorf" || name == "errors.Join" ||
			strings.Contains(name, "Error") || strings.Contains(name, "Err")
	}
	return false
}

const maxArgs = 60

// Text renders an expression; call args are cut to 60 chars.
func Text(e ast.Expr) string {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return types.ExprString(e)
	}
	args := exprList(call.Args)
	if call.Ellipsis != token.NoPos {
		args += "..."
	}
	if r := []rune(args); len(r) > maxArgs {
		args = string(r[:maxArgs]) + "…"
	}
	return types.ExprString(call.Fun) + "(" + args + ")"
}

func exprList(es []ast.Expr) string {
	parts := make([]string, len(es))
	for i, e := range es {
		parts[i] = types.ExprString(e)
	}
	return strings.Join(parts, ", ")
}

func stmtText(s ast.Stmt) string {
	switch s := s.(type) {
	case *ast.AssignStmt:
		return exprList(s.Lhs) + " " + s.Tok.String() + " " + exprList(s.Rhs)
	case *ast.ExprStmt:
		return types.ExprString(s.X)
	case *ast.SendStmt:
		return types.ExprString(s.Chan) + " <- " + types.ExprString(s.Value)
	}
	return ""
}
