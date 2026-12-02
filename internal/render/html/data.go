// Package html writes the single-file HTML viewer (spec §5).
package html

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"routeflow/internal/expand"
	"sort"
	"strings"

	"routeflow/internal/model"
	"routeflow/internal/render/md"
)

// Page is the data inlined into index.html.
type Page struct {
	Output   *model.Output
	Diagrams map[string]Diagrams // endpoint ID →
	Overview Overview
	Root     string // module dir with "/" separators, for vscode:// links
	// Aliases maps the short keys used in click lines ("f12") to FuncIDs.
	// Mermaid's click call args cannot hold ")", which most FuncIDs contain.
	Aliases map[string]model.FuncID
}

// Diagrams holds one endpoint's drawings. Flow includes the click lines.
type Diagrams struct {
	Flow, Seq, Tree, Markdown string
	TreeFuncs                 []model.FuncID  // one per Tree line
	Sum                       *expand.SumNode // summary tree drawn by views.js
}

type Overview struct {
	Endpoints  int
	Funcs      int
	Sinks      map[string]int // sink kind → call sites
	CRUD       []CRUDRow
	Components string // Mermaid flowchart
}

type CRUDRow struct {
	Resource                     string
	Create, Read, Update, Delete int
}

// Build assembles the page. It does not modify out: funcs are copied so that
// Source never reaches routeflow.json.
func Build(out *model.Output, rendered map[string]md.Rendered, root string, noSource bool) *Page {
	cp := *out
	cp.Funcs = make(map[model.FuncID]*model.Func, len(out.Funcs))
	files := map[string][]string{}
	for id, f := range out.Funcs {
		g := *f
		g.Source = ""
		if !noSource {
			g.Source = source(files, root, f)
		}
		cp.Funcs[id] = &g
	}
	p := &Page{
		Output:   &cp,
		Diagrams: map[string]Diagrams{},
		Root:     filepath.ToSlash(root),
		Overview: overview(&cp),
		Aliases:  map[string]model.FuncID{},
	}
	ids := make([]string, 0, len(out.Funcs))
	for id := range out.Funcs {
		ids = append(ids, string(id))
	}
	sort.Strings(ids)
	alias := map[string]string{}
	for i, id := range ids {
		alias[id] = fmt.Sprintf("f%d", i+1)
		p.Aliases[alias[id]] = model.FuncID(id)
	}
	for id, r := range rendered {
		var flow strings.Builder
		flow.WriteString(r.Flow)
		for _, c := range r.Clicks {
			flow.WriteString(aliasClick(c, alias) + "\n")
		}
		p.Diagrams[id] = Diagrams{Flow: flow.String(), Seq: r.Seq, Tree: r.Tree, Markdown: r.Doc, TreeFuncs: r.TreeFuncs, Sum: r.Sum}
	}
	return p
}

var clickRe = regexp.MustCompile(`^(click \S+ call rfShow\(")(.*)("\))$`)

// aliasClick swaps the FuncID in a click line for its short alias.
func aliasClick(line string, alias map[string]string) string {
	m := clickRe.FindStringSubmatch(line)
	if m == nil || alias[m[2]] == "" {
		return line
	}
	return m[1] + alias[m[2]] + m[3]
}

// source returns lines Pos.Line..EndLine of f's file, reading each file once.
func source(files map[string][]string, root string, f *model.Func) string {
	if f.Pos.File == "" || f.Pos.Line < 1 || f.EndLine < f.Pos.Line {
		return ""
	}
	lines, ok := files[f.Pos.File]
	if !ok {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f.Pos.File)))
		if err == nil {
			lines = strings.Split(string(data), "\n")
		}
		files[f.Pos.File] = lines
	}
	if f.Pos.Line > len(lines) {
		return ""
	}
	end := min(f.EndLine, len(lines))
	return strings.Join(lines[f.Pos.Line-1:end], "\n")
}

func overview(out *model.Output) Overview {
	ov := Overview{
		Endpoints:  len(out.Endpoints),
		Funcs:      len(out.Funcs),
		Sinks:      map[string]int{},
		Components: md.ComponentGraph(out),
	}
	for _, f := range out.Funcs {
		walk(f.Body, func(c *model.Call) {
			if c.Sink != nil {
				ov.Sinks[c.Sink.Kind]++
			}
		})
	}
	rows := map[string]*CRUDRow{}
	for _, ep := range out.Endpoints {
		if ep.Resource == "" || ep.CRUD == "" {
			continue
		}
		r := rows[ep.Resource]
		if r == nil {
			r = &CRUDRow{Resource: ep.Resource}
			rows[ep.Resource] = r
		}
		switch ep.CRUD {
		case "Create":
			r.Create++
		case "Read":
			r.Read++
		case "Update":
			r.Update++
		case "Delete":
			r.Delete++
		}
	}
	for _, r := range rows {
		ov.CRUD = append(ov.CRUD, *r)
	}
	sort.Slice(ov.CRUD, func(i, j int) bool { return ov.CRUD[i].Resource < ov.CRUD[j].Resource })
	return ov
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

// JSON encodes the page so it is safe inside <script type="application/json">:
// "</" becomes "<\/" and "<!--" becomes "<\u0021--". Both are valid JSON escapes.
func (p *Page) JSON() ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(p); err != nil {
		return nil, err
	}
	b := bytes.ReplaceAll(bytes.TrimSpace(buf.Bytes()), []byte("</"), []byte(`<\/`))
	return bytes.ReplaceAll(b, []byte("<!--"), []byte(`<\u0021--`)), nil
}
