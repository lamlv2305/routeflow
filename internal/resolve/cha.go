// Package resolve finds the implementations an interface call may reach.
package resolve

import (
	"go/types"
	"sort"
	"strings"

	"routeflow/internal/classify"
	"routeflow/internal/flow"
	"routeflow/internal/load"
	"routeflow/internal/model"
)

type Options struct{ IncludeMocks bool }

type impl struct {
	named     *types.Named
	method    *types.Func
	decorator bool
	pos       model.Pos
}

// Targets resolves iface.method to its implementations in the main module (CHA),
// dropping mocks and folding decorators into a chain in front of each core impl.
func Targets(p *load.Program, iface *types.Named, method string, opt Options) []model.Target {
	it, ok := iface.Underlying().(*types.Interface)
	if !ok {
		return nil
	}
	var impls []impl
	for _, pkg := range p.Pkgs {
		scope := pkg.Types.Scope()
		for _, name := range scope.Names() {
			tn, ok := scope.Lookup(name).(*types.TypeName)
			if !ok || tn.IsAlias() {
				continue
			}
			named, ok := tn.Type().(*types.Named)
			if !ok || named.TypeParams().Len() > 0 { // ponytail: generic impls skipped; instantiate per use if needed
				continue
			}
			if _, isIface := named.Underlying().(*types.Interface); isIface {
				continue
			}
			ptr := types.NewPointer(named)
			if !types.Implements(named, it) && !types.Implements(ptr, it) {
				continue
			}
			pos := p.RelPos(tn.Pos())
			if !opt.IncludeMocks && isMock(tn.Name(), pos.File) {
				continue
			}
			obj, _, _ := types.LookupFieldOrMethod(ptr, true, tn.Pkg(), method)
			fn, ok := obj.(*types.Func)
			if !ok || p.FuncOf(fn) == nil {
				continue
			}
			impls = append(impls, impl{named: named, method: fn, decorator: wraps(named, iface), pos: pos})
		}
	}
	sort.Slice(impls, func(i, j int) bool {
		if impls[i].pos.File != impls[j].pos.File {
			return impls[i].pos.File < impls[j].pos.File
		}
		return impls[i].pos.Line < impls[j].pos.Line
	})
	var cores, decos []impl
	for _, im := range impls {
		if im.decorator {
			decos = append(decos, im)
		} else {
			cores = append(cores, im)
		}
	}
	if len(cores) == 0 {
		cores, decos = decos, nil
	}
	var decoIDs []model.FuncID
	for _, d := range decos {
		decoIDs = append(decoIDs, load.FuncIDOf(d.method))
	}
	var out []model.Target
	for _, c := range cores {
		out = append(out, model.Target{Func: load.FuncIDOf(c.method), Decorators: decoIDs, Alt: len(cores) > 1})
	}
	return out
}

func isMock(name, file string) bool {
	base := file[strings.LastIndex(file, "/")+1:]
	return strings.HasPrefix(name, "Mock") || strings.HasPrefix(name, "Fake") || strings.HasPrefix(name, "Stub") ||
		strings.HasPrefix(base, "mock_") || strings.Contains("/"+file, "/mocks/") || strings.Contains(file, "testutil")
}

// wraps reports whether the struct has a field of the interface type (a decorator).
func wraps(named *types.Named, iface *types.Named) bool {
	st, ok := named.Underlying().(*types.Struct)
	if !ok {
		return false
	}
	for field := range st.Fields() {
		if types.Identical(field.Type(), iface) {
			return true
		}
	}
	return false
}

// Hook returns a flow.Resolve that fills Call.Targets for interface calls.
func Hook(p *load.Program, cls *classify.Classifier, opt Options) flow.Resolve {
	cache := map[string][]model.Target{}
	return func(c *model.Call) {
		named, method := cls.IfaceOf(c)
		if named == nil {
			return
		}
		key := named.Obj().Pkg().Path() + "." + named.Obj().Name() + "." + method
		ts, ok := cache[key]
		if !ok {
			ts = Targets(p, named, method, opt)
			cache[key] = ts
		}
		c.Targets = append([]model.Target(nil), ts...)
	}
}
