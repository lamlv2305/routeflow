// Command routeflow writes per-endpoint flowcharts and sequence diagrams for a Go service.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"routeflow/internal/classify"
	"routeflow/internal/expand"
	"routeflow/internal/flow"
	"routeflow/internal/load"
	"routeflow/internal/model"
	"routeflow/internal/render/html"
	"routeflow/internal/render/md"
	"routeflow/internal/resolve"
	"routeflow/internal/routes"
)

type Config struct {
	Dir, Out, Tags string
	Patterns       []string
	Sinks          []string
	IncludeMocks   bool
	Depth          int
	MaxNodes       int
	MaxSeq         int
	HideLeaf       bool
	NoSource       bool
	Only           string
}

type multiFlag []string

func (m *multiFlag) String() string     { return fmt.Sprint(*m) }
func (m *multiFlag) Set(v string) error { *m = append(*m, v); return nil }

func parseFlags(args []string) (Config, error) {
	var c Config
	fs := flag.NewFlagSet("routeflow", flag.ContinueOnError)
	fs.StringVar(&c.Dir, "dir", ".", "module directory")
	fs.StringVar(&c.Out, "out", "routeflow-out", "output directory")
	fs.StringVar(&c.Tags, "tags", "", "build tags")
	fs.Var((*multiFlag)(&c.Sinks), "sink", "extra sink rule prefix=kind:Name (repeatable)")
	fs.BoolVar(&c.IncludeMocks, "include-mocks", false, "keep mock implementations")
	fs.IntVar(&c.Depth, "depth", 10, "max inlining depth")
	fs.IntVar(&c.MaxNodes, "max-nodes", 350, "flowchart node budget per endpoint")
	fs.IntVar(&c.MaxSeq, "max-seq", 600, "sequence line budget per endpoint")
	fs.BoolVar(&c.HideLeaf, "hide-leaf", false, "drop pure helper calls")
	fs.BoolVar(&c.NoSource, "no-source", false, "do not embed func source in index.html")
	fs.StringVar(&c.Only, "only", "", "only endpoints whose path contains this")
	if err := fs.Parse(args); err != nil {
		return c, err
	}
	c.Patterns = fs.Args()
	if len(c.Patterns) == 0 {
		c.Patterns = []string{"./..."}
	}
	return c, nil
}

func run(cfg Config, stdout, stderr io.Writer) error {
	prog, err := load.Load(cfg.Dir, cfg.Patterns, cfg.Tags)
	if err != nil {
		return err
	}
	var sinks []classify.SinkRule
	for _, s := range cfg.Sinks {
		r, err := classify.ParseSinkFlag(s)
		if err != nil {
			return err
		}
		sinks = append(sinks, r)
	}
	st := routes.Propagate(prog)
	out := &model.Output{
		Version:   1,
		Module:    prog.Module,
		Endpoints: filter(routes.Endpoints(prog, st, routes.Discover(prog)), cfg.Only),
	}
	var roots []model.FuncID
	for _, ep := range out.Endpoints {
		roots = append(roots, ep.Func, ep.Factory)
		for _, b := range ep.Bound {
			roots = append(roots, b.Func)
		}
	}
	cls := classify.New(prog, sinks)
	out.Funcs = flow.Collect(prog, roots, cls.Classify, resolve.Hook(prog, cls, resolve.Options{IncludeMocks: cfg.IncludeMocks}))
	classify.Annotate(out.Funcs)
	sort.Strings(prog.Warnings)
	out.Warnings = prog.Warnings
	for _, w := range prog.Warnings {
		fmt.Fprintln(stderr, "warning:", w)
	}
	if err := os.MkdirAll(cfg.Out, 0o755); err != nil {
		return err
	}
	opt := expand.Options{Depth: cfg.Depth, MaxNodes: cfg.MaxNodes, HideLeaf: cfg.HideLeaf}
	rendered, err := md.Write(cfg.Out, out, opt, cfg.MaxSeq)
	if err != nil {
		return err
	}
	if err := model.WriteJSON(filepath.Join(cfg.Out, "routeflow.json"), out); err != nil {
		return err
	}
	if err := html.Write(cfg.Out, html.Build(out, rendered, prog.Root, cfg.NoSource)); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "loaded %d packages, %d endpoints, %d warnings\n", len(prog.Pkgs), len(out.Endpoints), len(prog.Warnings))
	return nil
}

func filter(eps []model.Endpoint, only string) []model.Endpoint {
	if only == "" {
		return eps
	}
	var out []model.Endpoint
	for _, e := range eps {
		if strings.Contains(e.Path, only) {
			out = append(out, e)
		}
	}
	return out
}

func main() {
	cfg, err := parseFlags(os.Args[1:])
	if err != nil {
		os.Exit(2)
	}
	if err := run(cfg, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "routeflow:", err)
		os.Exit(1)
	}
}
