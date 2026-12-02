package md

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"routeflow/internal/expand"
	"routeflow/internal/model"
)

// Rendered holds everything drawn for one endpoint.
type Rendered struct {
	Flow      string
	Clicks    []string
	Seq       string
	Tree      string
	TreeFuncs []model.FuncID // one per Tree line: the func that line belongs to
	Doc       string
	// Summary: one box per function that reaches I/O or a response.
	SumFlow string
	SumSeq  string
	Sum     *expand.SumNode // same tree as data, for the HTML viewer
}

// Render expands and draws one endpoint, and fills its Touches and Responses.
func Render(out *model.Output, ep *model.Endpoint, opt expand.Options, maxSeq int) Rendered {
	fr := expand.Endpoint(out, ep, opt)
	ep.Touches, ep.Responses = expand.Summarize(fr)
	ep.Publishes = expand.ReachPublishes(out.Funcs, ep.Func, expand.Publishes(fr))
	if ep.Kind == "grpc" || ep.Kind == "connect" {
		ep.Responses = expand.AddRPCOK(fr, ep.Responses)
	}
	var r Rendered
	r.Flow, r.Clicks = Flowchart(ep.Method+" "+ep.Path, fr)
	r.Seq = Sequence(ep, fr, maxSeq)
	r.Tree, r.TreeFuncs = CallTreeFuncs(fr)
	sum := expand.Compact(fr)
	r.SumFlow = SummaryFlow(ep, sum)
	r.SumSeq = SummarySeq(ep, sum)
	r.Sum = sum.JSON()
	r.Doc = EndpointDoc(out, ep, r)
	return r
}

func code(s string) string { return "`" + strings.ReplaceAll(s, "`", "'") + "`" }

// EndpointDoc renders the endpoint page (spec §4.1). No click lines: GitHub does not get them.
func EndpointDoc(out *model.Output, ep *model.Endpoint, r Rendered) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# `%s %s`\n\n", ep.Method, ep.Path)
	b.WriteString("| | |\n|---|---|\n")
	fmt.Fprintf(&b, "| Handler | %s |\n", code(ep.Handler))
	if f := out.Funcs[ep.Func]; f != nil {
		fmt.Fprintf(&b, "| Defined at | `%s:%d` |\n", f.Pos.File, f.Pos.Line)
	}
	fmt.Fprintf(&b, "| Registered at | `%s:%d` (%s) |\n", ep.Registered.File, ep.Registered.Line, ep.Router)
	if ep.CRUD != "" {
		fmt.Fprintf(&b, "| CRUD | %s · resource `%s` |\n", ep.CRUD, ep.Resource)
	}
	if len(ep.Middleware) > 0 {
		var mw []string
		for _, m := range ep.Middleware {
			mw = append(mw, code(m))
		}
		fmt.Fprintf(&b, "| Middleware | %s |\n", strings.Join(mw, " → "))
	}
	if len(ep.Touches) > 0 {
		fmt.Fprintf(&b, "| Touches | %s |\n", touchText(ep.Touches))
	}
	if len(ep.Responses) > 0 {
		var rs []string
		for _, x := range ep.Responses {
			rs = append(rs, code(x.Label))
		}
		fmt.Fprintf(&b, "| Responses | %s |\n", strings.Join(rs, ", "))
	}
	fmt.Fprintf(&b, "\n## Summary\n\n```mermaid\n%s```\n", r.SumFlow)
	fmt.Fprintf(&b, "\n## Summary sequence\n\n```mermaid\n%s```\n", r.SumSeq)
	fmt.Fprintf(&b, "\n## Flowchart\n\n```mermaid\n%s```\n", r.Flow)
	fmt.Fprintf(&b, "\n## Sequence\n\n```mermaid\n%s```\n", r.Seq)
	fmt.Fprintf(&b, "\n## Call tree\n\n%s", r.Tree)
	return b.String()
}

// touchText groups ops by system: "Redis: `Del`, `Get`".
func touchText(ts []model.Touch) string {
	var order []string
	ops := map[string][]string{}
	for _, t := range ts {
		if _, ok := ops[t.System]; !ok {
			order = append(order, t.System)
		}
		ops[t.System] = append(ops[t.System], code(t.Op))
	}
	var parts []string
	for _, s := range order {
		parts = append(parts, s+": "+strings.Join(ops[s], ", "))
	}
	return strings.Join(parts, " · ")
}

// Readme renders the index: endpoint table, CRUD matrix, component graph.
func Readme(out *model.Output) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s — endpoints\n\n", out.Module)
	b.WriteString("| Method | Path | Handler | CRUD | Touches |\n|---|---|---|---|---|\n")
	var subs, jobs []model.Endpoint
	for _, ep := range out.Endpoints {
		switch ep.Kind {
		case "consumer":
			subs = append(subs, ep)
			continue
		case "job":
			jobs = append(jobs, ep)
			continue
		}
		fmt.Fprintf(&b, "| %s | [`%s`](endpoints/%s.md) | %s | %s | %s |\n",
			ep.Method, ep.Path, ep.ID, code(ep.Handler), ep.CRUD, strings.ReplaceAll(touchText(ep.Touches), "|", "\\|"))
	}
	if len(subs) > 0 {
		b.WriteString("\n## Consumers\n\n| Consumer | Topics | Handler |\n|---|---|---|\n")
		for _, ep := range subs {
			fmt.Fprintf(&b, "| [`%s`](endpoints/%s.md) | %s | %s |\n", ep.Path, ep.ID, strings.Join(ep.Topics, ", "), code(ep.Handler))
		}
	}
	if len(jobs) > 0 {
		b.WriteString("\n## Jobs\n\n| Job | Schedule | Handler |\n|---|---|---|\n")
		for _, ep := range jobs {
			fmt.Fprintf(&b, "| [`%s`](endpoints/%s.md) | %s | %s |\n", ep.Path, ep.ID, strings.ReplaceAll(strings.Join(ep.Schedule, ", "), "|", "\\|"), code(ep.Handler))
		}
	}
	if len(out.Topics) > 0 {
		b.WriteString("\n## Topics\n\n| Topic | Publishers | Consumers |\n|---|---|---|\n")
		for _, t := range out.Topics {
			fmt.Fprintf(&b, "| `%s` | %s | %s |\n", t.Name, strings.Join(t.Publishers, ", "), strings.Join(t.Consumers, ", "))
		}
	}

	b.WriteString("\n## CRUD matrix\n\n| Resource | C | R | U | D |\n|---|---|---|---|---|\n")
	matrix := map[string]map[string]int{}
	for _, ep := range out.Endpoints {
		if ep.Resource == "" || ep.CRUD == "" {
			continue
		}
		if matrix[ep.Resource] == nil {
			matrix[ep.Resource] = map[string]int{}
		}
		matrix[ep.Resource][ep.CRUD]++
	}
	var res []string
	for r := range matrix {
		res = append(res, r)
	}
	sort.Strings(res)
	for _, r := range res {
		row := []string{r}
		for _, op := range []string{"Create", "Read", "Update", "Delete"} {
			cell := ""
			if n := matrix[r][op]; n > 0 {
				cell = fmt.Sprint(n)
			}
			row = append(row, cell)
		}
		fmt.Fprintf(&b, "| %s |\n", strings.Join(row, " | "))
	}

	b.WriteString("\n## Components\n\n```mermaid\n" + ComponentGraph(out) + "```\n")
	return b.String()
}

const maxComponentEdges = 300

// ComponentGraph draws component → component edges labeled with the number of call sites.
func ComponentGraph(out *model.Output) string {
	type pair struct{ a, b string }
	counts := map[pair]int{}
	for _, f := range out.Funcs {
		walk(f.Body, func(c *model.Call) {
			var targets []model.FuncID
			if c.Callee != "" {
				targets = append(targets, c.Callee)
			}
			for _, t := range c.Targets {
				targets = append(targets, t.Func)
			}
			for _, t := range targets {
				if g := out.Funcs[t]; g != nil && g.Component != f.Component {
					counts[pair{f.Component, g.Component}]++
				}
			}
			if c.Sink != nil {
				counts[pair{f.Component, c.Sink.System}]++
			}
		})
	}
	var keys []pair
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].a != keys[j].a {
			return keys[i].a < keys[j].a
		}
		return keys[i].b < keys[j].b
	})
	ids := map[string]string{}
	id := func(s string) string {
		if v, ok := ids[s]; ok {
			return v
		}
		ids[s] = fmt.Sprintf("c%d", len(ids)+1)
		return ids[s]
	}
	// Mermaid refuses more than 500 edges; keep the busiest ones.
	omitted := 0
	if len(keys) > maxComponentEdges {
		sort.SliceStable(keys, func(i, j int) bool { return counts[keys[i]] > counts[keys[j]] })
		omitted = len(keys) - maxComponentEdges
		keys = keys[:maxComponentEdges]
		sort.SliceStable(keys, func(i, j int) bool {
			if keys[i].a != keys[j].a {
				return keys[i].a < keys[j].a
			}
			return keys[i].b < keys[j].b
		})
	}
	var b strings.Builder
	b.WriteString("flowchart LR\n")
	if omitted > 0 {
		fmt.Fprintf(&b, "  %%%% %d lighter edges omitted (Mermaid edge limit)\n", omitted)
	}
	for _, k := range keys {
		fmt.Fprintf(&b, "  %s[\"%s\"] -->|%d| %s[\"%s\"]\n", id(k.a), EscapeLabel(k.a), counts[k], id(k.b), EscapeLabel(k.b))
	}
	return b.String()
}

func walk(steps []model.Step, f func(*model.Call)) {
	for i := range steps {
		s := &steps[i]
		if s.Call != nil {
			f(s.Call)
		}
		walk(s.Then, f)
		walk(s.Else, f)
		walk(s.Body, f)
		for _, c := range s.Cases {
			walk(c.Body, f)
		}
	}
}

// rpcSystem maps a served RPC kind to the System its client sinks use.
var rpcSystem = map[string]string{"grpc": "gRPC", "connect": "Connect"}

// Write renders every endpoint into dir/endpoints/<ID>.md and dir/README.md.
// It returns the rendered diagrams by endpoint ID for other outputs.
func Write(dir string, out *model.Output, opt expand.Options, maxSeq int) (map[string]Rendered, error) {
	if err := os.MkdirAll(filepath.Join(dir, "endpoints"), 0o755); err != nil {
		return nil, err
	}
	all := map[string]Rendered{}
	for i := range out.Endpoints {
		ep := &out.Endpoints[i]
		r := Render(out, ep, opt, maxSeq)
		all[ep.ID] = r
		if err := os.WriteFile(filepath.Join(dir, "endpoints", ep.ID+".md"), []byte(r.Doc), 0o644); err != nil {
			return nil, err
		}
	}
	out.Topics = model.Topics(out.Endpoints)
	sums, served := map[string]*expand.SumNode{}, map[string]string{}
	for _, ep := range out.Endpoints {
		sums[ep.ID] = all[ep.ID].Sum
		if sys, ok := rpcSystem[ep.Kind]; ok {
			served[sys+" "+ep.Path] = ep.ID
		}
	}
	for id, r := range all {
		r.Sum = expand.LinkRPC(sums, served, id)
		all[id] = r
	}
	return all, os.WriteFile(filepath.Join(dir, "README.md"), []byte(Readme(out)), 0o644)
}
