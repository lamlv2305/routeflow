// Package plugintest loads the shop fixture once and reports what the plugins find in it.
package plugintest

import (
	"fmt"
	"go/ast"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
	"testing"

	"routeflow/internal/classify"
	"routeflow/internal/load"
	"routeflow/internal/model"
	"routeflow/internal/routes"
)

var (
	once sync.Once
	prog *load.Program
	err  error
)

// Shop returns the loaded testdata/shop module.
func Shop(t *testing.T) *load.Program {
	t.Helper()
	once.Do(func() {
		_, file, _, _ := runtime.Caller(0)
		prog, err = load.Load(filepath.Join(filepath.Dir(file), "../../../testdata/shop"), nil, "")
	})
	if err != nil {
		t.Fatal(err)
	}
	return prog
}

// Sinks lists the sink calls in pkg as "System Op" or "System Op topic", sorted and deduped.
func Sinks(t *testing.T, pkg string) []string {
	p := Shop(t)
	c := classify.New(p, nil)
	seen := map[string]bool{}
	for _, n := range p.Funcs {
		if n.Pkg == nil || n.Pkg.Path != pkg || n.Body() == nil {
			continue
		}
		ast.Inspect(n.Body(), func(x ast.Node) bool {
			if _, lit := x.(*ast.FuncLit); lit {
				return false // its own FuncNode
			}
			if call, ok := x.(*ast.CallExpr); ok {
				if out := c.Classify(n.Pkg, n, call); out != nil && out.Sink != nil {
					s := fmt.Sprintf("%s %s", out.Sink.System, out.Sink.Op)
					if out.Sink.Topic != "" {
						s += " " + out.Sink.Topic
					}
					seen[s] = true
				}
			}
			return true
		})
	}
	var out []string
	for s := range seen {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

// Entries returns the consumers and jobs registered with router, by path.
func Entries(t *testing.T, router string) map[string]model.Endpoint {
	out := map[string]model.Endpoint{}
	for _, ep := range routes.DiscoverEntries(Shop(t)) {
		if ep.Router == router {
			out[ep.Path] = ep
		}
	}
	return out
}
