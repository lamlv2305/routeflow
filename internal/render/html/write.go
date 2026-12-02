package html

import (
	_ "embed"
	"os"
	"path/filepath"
	"strings"
)

var (
	//go:embed index.html
	indexTmpl string
	//go:embed app.js
	appJS string
	//go:embed app.css
	appCSS string
	//go:embed views.js
	viewsJS string
)

// Write renders p into dir/index.html: one file with CSS, JS and data inlined.
func Write(dir string, p *Page) error {
	data, err := p.JSON()
	if err != nil {
		return err
	}
	// One pass, so placeholders inside the data or the JS are never substituted again.
	page := strings.NewReplacer(
		"/*RF_CSS*/", appCSS,
		"/*RF_VIEWS*/", viewsJS,
		"/*RF_JS*/", appJS,
		"/*RF_DATA*/", string(data),
	).Replace(indexTmpl)
	return os.WriteFile(filepath.Join(dir, "index.html"), []byte(page), 0o644)
}
