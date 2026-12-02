package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite golden files")

func runShop(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	cfg, _ := parseFlags([]string{"-dir", "../../testdata/shop", "-out", dir})
	if err := run(cfg, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestGoldenShop(t *testing.T) {
	got, err := os.ReadFile(filepath.Join(runShop(t), "routeflow.json"))
	if err != nil {
		t.Fatal(err)
	}
	golden := "../../testdata/golden/shop.json"
	if *update {
		if err := os.WriteFile(golden, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("routeflow.json differs from golden; run go test ./cmd/routeflow -update and review the diff")
	}
}

func TestDeterministic(t *testing.T) {
	a, _ := os.ReadFile(filepath.Join(runShop(t), "routeflow.json"))
	b, _ := os.ReadFile(filepath.Join(runShop(t), "routeflow.json"))
	if !bytes.Equal(a, b) {
		t.Fatal("two runs differ")
	}
}

func TestGoldenMarkdown(t *testing.T) {
	dir := runShop(t)
	for _, f := range []string{"endpoints/put-api-v1-users-id.md", "README.md"} {
		got, err := os.ReadFile(filepath.Join(dir, f))
		if err != nil {
			t.Fatal(err)
		}
		golden := filepath.Join("../../testdata/golden", filepath.Base(f))
		if *update {
			os.WriteFile(golden, got, 0o644)
		}
		want, _ := os.ReadFile(golden)
		if !bytes.Equal(got, want) {
			t.Fatalf("%s differs from golden", f)
		}
	}
}

func TestOnlyFilter(t *testing.T) {
	dir := t.TempDir()
	cfg, _ := parseFlags([]string{"-dir", "../../testdata/shop", "-out", dir, "-only", "/users"})
	if err := run(cfg, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "endpoints", "get-healthz.md")); err == nil {
		t.Fatal("-only did not filter")
	}
	if _, err := os.Stat(filepath.Join(dir, "endpoints", "put-api-v1-users-id.md")); err != nil {
		t.Fatal(err)
	}
}

// TestViewerLoads parses and renders every diagram in index.html with Mermaid 11 and
// drives the viewer in jsdom (sidebar, tabs, drawer, call tree).
// Opt-in: ROUTEFLOW_VIEWER_CHECK=1 and MERMAID_NODE_MODULES=<dir with mermaid@11 and jsdom>.
func TestViewerLoads(t *testing.T) {
	if os.Getenv("ROUTEFLOW_VIEWER_CHECK") != "1" {
		t.Skip("set ROUTEFLOW_VIEWER_CHECK=1 and MERMAID_NODE_MODULES to run")
	}
	dir := runShop(t)
	out, err := exec.Command("node", "../../scripts/viewer-check.mjs", filepath.Join(dir, "index.html")).CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	t.Log(strings.TrimSpace(string(out)))
}

func TestIndexWritten(t *testing.T) {
	dir := t.TempDir()
	cfg, _ := parseFlags([]string{"-dir", "../../testdata/shop", "-out", dir, "-no-source"})
	if err := run(cfg, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `id="rf-data"`) || strings.Contains(string(b), `"Source":`) {
		t.Fatal("index.html missing data, or has source despite -no-source")
	}
}

// TestMermaidRenders parses every generated diagram with Mermaid 11 via Node.
// Opt-in: ROUTEFLOW_MERMAID_CHECK=1 and MERMAID_NODE_MODULES=<dir with mermaid@11 and jsdom>.
func TestMermaidRenders(t *testing.T) {
	if os.Getenv("ROUTEFLOW_MERMAID_CHECK") != "1" {
		t.Skip("set ROUTEFLOW_MERMAID_CHECK=1 and MERMAID_NODE_MODULES to run")
	}
	// Default budgets, then tight budgets/depths: cut diagrams must stay valid Mermaid.
	for _, extra := range [][]string{nil, {"-max-seq", "5", "-max-nodes", "3"}, {"-max-seq", "17", "-max-nodes", "9"}, {"-depth", "1", "-hide-leaf"}} {
		dir := t.TempDir()
		cfg, _ := parseFlags(append([]string{"-dir", "../../testdata/shop", "-out", dir}, extra...))
		if err := run(cfg, io.Discard, io.Discard); err != nil {
			t.Fatal(err)
		}
		files, _ := filepath.Glob(filepath.Join(dir, "endpoints", "*.md"))
		files = append(files, filepath.Join(dir, "README.md"))
		out, err := exec.Command("node", append([]string{"../../scripts/mermaid-check.mjs"}, files...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("flags %v: %v\n%s", extra, err, out)
		}
		t.Logf("flags %v: %s", extra, strings.TrimSpace(string(out)))
	}
}

// A consumer that calls the module's own gRPC service shows the served handler's tree.
func TestSummaryFollowsOwnRPC(t *testing.T) {
	page, err := os.ReadFile(filepath.Join(runShop(t), "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	const open = `<script id="rf-data" type="application/json">`
	s := string(page)
	i := strings.Index(s, open) + len(open)
	var d struct {
		Diagrams map[string]struct {
			Sum struct {
				S []struct{ Op string } `json:"s"`
				K []struct {
					F   string `json:"f"`
					Via string `json:"via"`
				} `json:"k"`
			}
		}
	}
	if err := json.Unmarshal([]byte(s[i:i+strings.Index(s[i:], "</script>")]), &d); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ ep, via, fn string }{
		{"sub-shop-order-created-shop-order-paid", "rpc-shop-user-v1-userservice-getuser", "shop/internal/user/grpcapi.(*Server).GetUser"}, // gRPC client
		{"sub-pushers", "rpc-shop-user-v1-userservice-getuser-2", "shop/internal/user/connectapi.(*Handler).GetUser"},                      // Connect client
	} {
		sum, ok := d.Diagrams[c.ep]
		if !ok {
			t.Errorf("no diagram for %s", c.ep)
			continue
		}
		if !hasOp(sum.Sum.S, "/shop.user.v1.UserService/GetUser") {
			t.Errorf("%s: rpc sink ops = %+v", c.ep, sum.Sum.S)
		}
		found := false
		for _, k := range sum.Sum.K {
			found = found || (k.Via == c.via && k.F == c.fn)
		}
		if !found {
			t.Errorf("%s: no inlined %s child: %+v", c.ep, c.fn, sum.Sum.K)
		}
	}
}

func hasOp(ss []struct{ Op string }, op string) bool {
	for _, s := range ss {
		if s.Op == op {
			return true
		}
	}
	return false
}
