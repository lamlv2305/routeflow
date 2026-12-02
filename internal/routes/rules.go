// Package routes finds route registrations, their prefixes and middleware, and their handlers.
package routes

import (
	"go/types"

	"routeflow/internal/plugins"
	"routeflow/internal/rules"
)

// Rule types come from the plugin contract; the aliases keep this package's names.
type (
	Rule      = rules.Route
	GroupRule = rules.Group
	MountRule = rules.Mount
	CtorRule  = rules.Ctor
	UseRule   = rules.Use
)

// Library-specific code still in core: gorilla's .Methods() narrowing and http.StripPrefix.
const (
	httpPkg = "net/http"
	muxPkg  = "github.com/gorilla/mux"
)

// set is the rule set of the built-in plugins.
var set = plugins.Default

// recvName returns the declared receiver type name of fn ("" for package funcs).
func recvName(fn *types.Func) string {
	sig, ok := fn.Type().(*types.Signature)
	if !ok || sig.Recv() == nil {
		return ""
	}
	t := sig.Recv().Type()
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	if n, ok := t.(*types.Named); ok {
		return n.Obj().Name()
	}
	return ""
}

func pkgPath(fn *types.Func) string {
	if fn.Pkg() == nil {
		return ""
	}
	return fn.Pkg().Path()
}

// Match finds the rule for fn, matching on package path, declared receiver type and name.
func Match(fn *types.Func) (Rule, bool) {
	if fn == nil {
		return Rule{}, false
	}
	pkg, recv := pkgPath(fn), recvName(fn)
	for _, r := range set.Routes {
		if r.Pkg == pkg && r.Recv == recv && r.Name == fn.Name() {
			return r, true
		}
	}
	return Rule{}, false
}

func matchGroup(fn *types.Func) (GroupRule, bool) {
	if fn == nil {
		return GroupRule{}, false
	}
	pkg, recv := pkgPath(fn), recvName(fn)
	for _, g := range set.Groups {
		if g.Pkg == pkg && g.Recv == recv && g.Name == fn.Name() {
			return g, true
		}
	}
	return GroupRule{}, false
}

func matchMount(fn *types.Func) (MountRule, bool) {
	if fn == nil {
		return MountRule{}, false
	}
	for _, m := range set.Mounts {
		if m.Pkg == pkgPath(fn) && m.Recv == recvName(fn) && m.Name == fn.Name() {
			return m, true
		}
	}
	return MountRule{}, false
}

func isCtor(fn *types.Func) bool {
	if fn == nil || recvName(fn) != "" {
		return false
	}
	for _, c := range set.Ctors {
		if c.Pkg == pkgPath(fn) && c.Name == fn.Name() {
			return true
		}
	}
	return false
}

func isUse(fn *types.Func) bool {
	if fn == nil {
		return false
	}
	for _, u := range set.Uses {
		if u.Pkg == pkgPath(fn) && u.Recv == recvName(fn) && u.Name == fn.Name() {
			return true
		}
	}
	return false
}
