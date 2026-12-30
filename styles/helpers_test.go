package styles

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/theme"
)

// renderCSS styles selector with props and returns the extracted CSS, the
// same way the global stylesheet is built.
func renderCSS(t *testing.T, selector string, props ...ApplyProp) string {
	t.Helper()
	return strings.Join(Rules(theme.Default, selector, props...), "\n")
}

func color(c string) ApplyProp { return CSSProperty("color", c) }
