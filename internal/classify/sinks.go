// Package classify tags calls (module, interface, sink, input, response...) and funcs (layer).
package classify

import (
	"fmt"
	"go/types"
	"slices"
	"strings"

	"routeflow/internal/model"
	"routeflow/internal/rules"
)

// SinkRule maps a package path prefix to an external system.
type SinkRule = rules.Sink

var recvName = rules.RecvName

var noiseMethods = map[string]bool{"Scan": true, "Next": true, "Close": true, "Err": true, "Result": true, "Val": true}

// ParseSinkFlag parses "prefix=kind:Name".
func ParseSinkFlag(s string) (SinkRule, error) {
	prefix, rest, ok := strings.Cut(s, "=")
	kind, name, ok2 := strings.Cut(rest, ":")
	if !ok || !ok2 || prefix == "" || kind == "" || name == "" {
		return SinkRule{}, fmt.Errorf("bad -sink %q, want prefix=kind:Name", s)
	}
	return SinkRule{Prefix: prefix, Kind: kind, System: name}, nil
}

func hasPathPrefix(path, prefix string) bool {
	if strings.HasSuffix(prefix, "/") {
		return strings.HasPrefix(path, prefix)
	}
	return path == prefix || strings.HasPrefix(path, prefix+"/")
}

// MatchSink returns the sink for fn. The longest prefix wins; on a tie the earlier rule wins.
func MatchSink(rs []SinkRule, fn *types.Func) (*model.Sink, bool) {
	s, _ := matchSink(rs, fn)
	return s, s != nil
}

func matchSink(rs []SinkRule, fn *types.Func) (*model.Sink, *SinkRule) {
	if fn == nil || fn.Pkg() == nil {
		return nil, nil
	}
	path, recv, name := fn.Pkg().Path(), recvName(fn), fn.Name()
	if noiseMethods[name] || recv == "Rows" || recv == "Row" || recv == "Result" || strings.HasSuffix(recv, "Cmd") {
		return nil, nil
	}
	var best *SinkRule
	for i := range rs {
		r := &rs[i]
		if !hasPathPrefix(path, r.Prefix) || (best != nil && len(r.Prefix) <= len(best.Prefix)) {
			continue
		}
		if len(r.Recv) > 0 && !contains(r.Recv, recv) {
			continue
		}
		if len(r.Methods) > 0 && !methodMatch(r.Methods, name) {
			continue
		}
		best = r
	}
	if best == nil {
		return nil, nil
	}
	s := &model.Sink{Kind: best.Kind, System: best.System, Op: name}
	if best.OnMatch != nil {
		best.OnMatch(path, s)
	}
	return s, best
}

func contains(xs []string, s string) bool {
	return slices.Contains(xs, s)
}

func methodMatch(ms []string, name string) bool {
	for _, m := range ms {
		if m == name || (strings.HasSuffix(m, "*") && strings.HasPrefix(name, strings.TrimSuffix(m, "*"))) {
			return true
		}
	}
	return false
}
