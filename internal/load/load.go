// Package load runs `go list` on a module and type-checks its packages:
// main-module packages from source, dependencies from compiled export data.
package load

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"routeflow/internal/model"
)

type Package struct {
	Path  string
	Dir   string
	Files []*ast.File
	Types *types.Package
	Info  *types.Info
}

type Program struct {
	Module   string
	Root     string
	Fset     *token.FileSet
	Pkgs     []*Package
	ByPath   map[string]*Package
	Warnings []string

	Funcs map[model.FuncID]*FuncNode
	byObj map[*types.Func]*FuncNode
	byLit map[*ast.FuncLit]*FuncNode
}

type listPkg struct {
	ImportPath string
	Dir        string
	GoFiles    []string
	CgoFiles   []string
	Export     string
	ImportMap  map[string]string
	Module     *struct {
		Path string
		Dir  string
		Main bool
	}
	Error *struct{ Err string }
}

// Load lists and type-checks the packages matched by patterns in the module at dir.
// Type errors do not stop loading; they are returned as Warnings.
func Load(dir string, patterns []string, tags string) (*Program, error) {
	root, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if len(patterns) == 0 {
		patterns = []string{"./..."}
	}
	args := []string{"list", "-e", "-deps", "-export", "-json"}
	if tags != "" {
		args = append(args, "-tags", tags)
	}
	args = append(args, patterns...)
	cmd := exec.Command("go", args...)
	cmd.Dir = root
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, runErr := cmd.Output()
	if len(out) == 0 {
		if runErr == nil {
			runErr = errors.New("no packages")
		}
		return nil, fmt.Errorf("go list: %v: %s", runErr, strings.TrimSpace(stderr.String()))
	}

	p := &Program{Root: root, Fset: token.NewFileSet(), ByPath: map[string]*Package{}}
	var mains []listPkg
	exports := map[string]string{}
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var lp listPkg
		if err := dec.Decode(&lp); err == io.EOF {
			break
		} else if err != nil {
			return nil, fmt.Errorf("decode go list: %w", err)
		}
		if lp.Module != nil && lp.Module.Main {
			if p.Module == "" {
				p.Module = lp.Module.Path
				if lp.Module.Dir != "" {
					p.Root = lp.Module.Dir
				}
			}
			mains = append(mains, lp)
			continue
		}
		if lp.Export != "" {
			exports[lp.ImportPath] = lp.Export
		}
	}

	gc := importer.ForCompiler(p.Fset, "gc", func(path string) (io.ReadCloser, error) {
		f, ok := exports[path]
		if !ok {
			return nil, fmt.Errorf("no export data for %q", path)
		}
		return os.Open(f)
	})

	for _, lp := range mains {
		// Compile errors also show up in lp.Error; the type checker reports them with clean positions.
		if lp.Error != nil && len(lp.GoFiles) == 0 {
			p.warn(p.relText(strings.TrimSpace(lp.Error.Err)))
		}
		pkg := p.check(lp, gc)
		p.Pkgs = append(p.Pkgs, pkg)
		p.ByPath[pkg.Path] = pkg
	}
	sort.Strings(p.Warnings)
	p.index()
	return p, nil
}

// importerFunc lets each package apply its own ImportMap while sharing one type universe.
type importerFunc func(path string) (*types.Package, error)

func (f importerFunc) Import(path string) (*types.Package, error) { return f(path) }

func (p *Program) check(lp listPkg, gc types.Importer) *Package {
	pkg := &Package{Path: lp.ImportPath, Dir: lp.Dir}
	for _, name := range append(append([]string{}, lp.GoFiles...), lp.CgoFiles...) {
		f, err := parser.ParseFile(p.Fset, filepath.Join(lp.Dir, name), nil, parser.ParseComments)
		if err != nil {
			p.warnErr(err)
		}
		if f != nil {
			pkg.Files = append(pkg.Files, f)
		}
	}
	imp := importerFunc(func(path string) (*types.Package, error) {
		if m, ok := lp.ImportMap[path]; ok {
			path = m
		}
		if dep, ok := p.ByPath[path]; ok {
			return dep.Types, nil
		}
		return gc.Import(path)
	})
	pkg.Info = &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
		Instances:  map[*ast.Ident]types.Instance{},
		Implicits:  map[ast.Node]types.Object{},
		Scopes:     map[ast.Node]*types.Scope{},
	}
	conf := types.Config{Importer: imp, Error: p.warnErr, FakeImportC: true}
	pkg.Types, _ = conf.Check(lp.ImportPath, p.Fset, pkg.Files, pkg.Info)
	return pkg
}

func (p *Program) warn(msg string) { p.Warnings = append(p.Warnings, msg) }

func (p *Program) warnErr(err error) {
	if te, ok := errors.AsType[types.Error](err); ok {
		pos := p.RelPos(te.Pos)
		p.warn(fmt.Sprintf("%s:%d: %s", pos.File, pos.Line, te.Msg))
		return
	}
	p.warn(p.relText(err.Error()))
}

// relText strips the module root from absolute paths inside a message.
func (p *Program) relText(s string) string {
	return strings.ReplaceAll(s, p.Root+string(filepath.Separator), "")
}

// Warn records a warning at pos, formatted with a module-relative position.
func (p *Program) Warn(pos token.Pos, format string, args ...any) {
	rp := p.RelPos(pos)
	p.warn(fmt.Sprintf("%s:%d: %s", rp.File, rp.Line, fmt.Sprintf(format, args...)))
}

// RelPos converts pos to a module-relative position.
func (p *Program) RelPos(pos token.Pos) model.Pos {
	if !pos.IsValid() {
		return model.Pos{}
	}
	tp := p.Fset.Position(pos)
	rel, err := filepath.Rel(p.Root, tp.Filename)
	if err != nil || strings.HasPrefix(rel, "..") {
		rel = tp.Filename
	}
	return model.Pos{File: filepath.ToSlash(rel), Line: tp.Line}
}
