package templ_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The CSP (cmd/blog/middleware.go) is default-src 'self' with no
// style-src or script-src 'unsafe-inline', so browsers silently drop
// style="" attributes and inline handlers. Catch them here instead.
func TestTemplatesHaveNoInlineStylesOrHandlers(t *testing.T) {
	banned := []string{` style="`, ` style={`, ` onclick=`, ` onsubmit=`, ` onchange=`, ` oninput=`}

	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".templ" {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for i, line := range strings.Split(string(src), "\n") {
			for _, b := range banned {
				if strings.Contains(line, b) {
					t.Errorf("%s:%d uses %q, which the CSP blocks; use a class or a data-* attribute", path, i+1, strings.TrimSpace(b))
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
