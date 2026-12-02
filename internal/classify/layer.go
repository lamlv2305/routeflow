package classify

import (
	"path"
	"regexp"

	"routeflow/internal/model"
)

var layerRules = []struct {
	re    *regexp.Regexp
	layer string
}{
	{regexp.MustCompile(`(?i)(handler|controller|server|api)s?$`), "handler"},
	{regexp.MustCompile(`(?i)(service|usecase|app)s?$`), "service"},
	{regexp.MustCompile(`(?i)(repo|repository|store|queries|db)s?$`), "repository"},
	{regexp.MustCompile(`(?i)(client|gateway|publisher|cache)s?$`), "adapter"},
}

// Layer classifies by receiver type name suffix first, then by package path segments (spec §4.4).
func Layer(recv, pkgPath string) string {
	if recv != "" {
		for _, r := range layerRules {
			if r.re.MatchString(recv) {
				return r.layer
			}
		}
	}
	for p := pkgPath; p != "." && p != "/" && p != ""; p = path.Dir(p) {
		seg := path.Base(p)
		for _, r := range layerRules {
			if r.re.MatchString(seg) {
				return r.layer
			}
		}
	}
	return "domain"
}

// Annotate sets Layer and Component on every func.
func Annotate(funcs map[model.FuncID]*model.Func) {
	for _, f := range funcs {
		f.Layer = Layer(f.Recv, f.Pkg)
		f.Component = path.Base(f.Pkg)
		if f.Recv != "" {
			f.Component += "." + f.Recv
		}
	}
}
