package html

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"routeflow/internal/expand"
	"routeflow/internal/model"
	"routeflow/internal/render/md"
)

// fixture writes a small module file and returns an output whose funcs point into it:
// handler h → service s with a SQL sink.
func fixture(t *testing.T) (root string, out *model.Output) {
	t.Helper()
	root = t.TempDir()
	src := "package api\n\nfunc (h *Handler) Do() {\n\t// </script><!-- x\n\th.svc.Do()\n}\n\nfunc (s *svc) Do() error {\n\treturn nil\n}\n"
	if err := os.WriteFile(filepath.Join(root, "api.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	s := &model.Func{ID: "m/api.(*svc).Do", Name: "(*svc).Do", Recv: "svc", Component: "api.svc", Layer: "service",
		Pos: model.Pos{File: "api.go", Line: 8}, EndLine: 10, Body: []model.Step{
			{Kind: model.StepCall, Call: &model.Call{Kind: model.CallSink, Text: "db.Exec(q)", Sink: &model.Sink{Kind: "db", System: "SQL DB", Op: "UPDATE users", Detail: "UPDATE users SET x=1"}}},
			{Kind: model.StepReturn, Values: "nil"},
		}}
	h := &model.Func{ID: "m/api.(*Handler).Do", Name: "(*Handler).Do", Recv: "Handler", Component: "api.Handler", Layer: "handler",
		Pos: model.Pos{File: "api.go", Line: 3}, EndLine: 6, Body: []model.Step{
			{Kind: model.StepCall, Call: &model.Call{Kind: model.CallModule, Callee: s.ID, Text: "h.svc.Do()"}},
			{Kind: model.StepCall, Call: &model.Call{Kind: model.CallResponse, Status: 200, Text: "c.JSON(200, x)"}},
		}}
	out = &model.Output{Version: 1, Module: "m", Funcs: map[model.FuncID]*model.Func{h.ID: h, s.ID: s}, Endpoints: []model.Endpoint{
		{ID: "put-x", Method: "PUT", Path: "/x", Handler: "h.Do", Func: h.ID, CRUD: "Update", Resource: "x"},
	}}
	return root, out
}

func build(t *testing.T, noSource bool) (*Page, string) {
	t.Helper()
	root, out := fixture(t)
	dir := t.TempDir()
	r, err := md.Write(dir, out, expand.Options{Depth: 10, MaxNodes: 350}, 600)
	if err != nil {
		t.Fatal(err)
	}
	return Build(out, r, root, noSource), dir
}

func TestPageJSONSafe(t *testing.T) {
	p, _ := build(t, false)
	src := p.Output.Funcs["m/api.(*Handler).Do"].Source
	if !strings.Contains(src, "</script>") || !strings.HasPrefix(src, "func (h *Handler) Do()") {
		t.Fatalf("source not embedded: %q", src)
	}
	b, err := p.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(b, []byte("</script")) || bytes.Contains(b, []byte("<!--")) {
		t.Fatal("payload can close the script element")
	}
	var back Page
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	if back.Output.Funcs["m/api.(*Handler).Do"].Source != src {
		t.Fatal("source changed by escaping")
	}
}

func TestBuildDoesNotMutateOutput(t *testing.T) {
	root, out := fixture(t)
	Build(out, nil, root, false)
	for _, f := range out.Funcs {
		if f.Source != "" {
			t.Fatal("Build set Source on the shared output")
		}
	}
}

func TestNoSource(t *testing.T) {
	p, _ := build(t, true)
	for id, f := range p.Output.Funcs {
		if f.Source != "" {
			t.Fatalf("%s has source", id)
		}
	}
}

func TestClicksOnlyInHTML(t *testing.T) {
	p, dir := build(t, false)
	d := p.Diagrams["put-x"]
	// Funcs sorted: f1 = (*Handler).Do, f2 = (*svc).Do. Mermaid args cannot hold ")".
	if !strings.Contains(d.Flow, `click sg1 call rfShow("f1")`) || p.Aliases["f1"] != "m/api.(*Handler).Do" {
		t.Fatalf("no aliased click lines in HTML flow:\n%s\n%v", d.Flow, p.Aliases)
	}
	if strings.Contains(d.Flow, `rfShow("m/`) {
		t.Fatal("raw FuncID left in a click line")
	}
	doc, err := os.ReadFile(filepath.Join(dir, "endpoints", "put-x.md"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(doc), "click ") {
		t.Fatal("click line in the .md doc")
	}
	if n := strings.Count(d.Tree, "\n"); n != len(d.TreeFuncs) {
		t.Fatalf("tree has %d lines, %d func ids", n, len(d.TreeFuncs))
	}
}

func TestOverview(t *testing.T) {
	p, _ := build(t, false)
	ov := p.Overview
	if ov.Endpoints != 1 || ov.Funcs != 2 || ov.Sinks["db"] != 1 {
		t.Fatalf("%+v", ov)
	}
	if len(ov.CRUD) != 1 || ov.CRUD[0].Update != 1 || !strings.Contains(ov.Components, "-->|1|") {
		t.Fatalf("%+v", ov)
	}
}

func TestWriteIndex(t *testing.T) {
	p, _ := build(t, false)
	dir := t.TempDir()
	if err := Write(dir, p); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	page := string(b)
	for _, want := range []string{`id="rf-data"`, `securityLevel:'loose'`, "mermaid@12.4.1/dist/mermaid.min.js", "window.rfShow"} {
		if !strings.Contains(page, want) {
			t.Fatalf("index.html lacks %q", want)
		}
	}
	const open = `<script id="rf-data" type="application/json">`
	i := strings.Index(page, open)
	j := strings.Index(page[i:], "</script>")
	if i < 0 || j < 0 {
		t.Fatal("no data script")
	}
	payload := strings.ReplaceAll(page[i+len(open):i+j], `<\/`, "</")
	var back Page
	if err := json.Unmarshal([]byte(payload), &back); err != nil {
		t.Fatal(err)
	}
	if len(back.Output.Endpoints) != 1 || back.Diagrams["put-x"].Flow == "" {
		t.Fatal("payload incomplete")
	}
	if strings.Contains(appJS, "</script") || strings.Contains(appCSS, "</style") {
		t.Fatal("embedded asset closes its element")
	}
}
