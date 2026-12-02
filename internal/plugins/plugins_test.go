package plugins_test

import (
	"strings"
	"testing"

	"routeflow/internal/plugins"
	"routeflow/internal/plugins/plugintest"
)

// TestTestedMeansUsed keeps the Tested flag honest: the shop fixture must import the library.
func TestTestedMeansUsed(t *testing.T) {
	used := map[string]bool{}
	for _, pkg := range plugintest.Shop(t).Pkgs {
		for _, imp := range pkg.Types.Imports() {
			used[imp.Path()] = true
		}
	}
	for _, p := range plugins.All() {
		found := false
		for path := range used {
			found = found || path == p.Name || strings.HasPrefix(path, strings.TrimSuffix(p.Name, "/")+"/")
		}
		if p.Tested && !found {
			t.Errorf("%s is marked Tested but testdata/shop does not import it", p.Name)
		}
		if !p.Tested && found {
			t.Errorf("%s is used by testdata/shop; mark it Tested", p.Name)
		}
	}
}
