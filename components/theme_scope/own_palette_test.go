package themescope

import (
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"strings"
	"testing"
)

// Inside an @scope block a bare selector only matches below the scope, so
// a scope that sets a scheme and a palette needs its palette written for
// itself too, or the scheme's default palette wins on it.
func TestScopeWithSchemeAndPaletteKeepsItsPalette(t *testing.T) {
	scope := Root(element.Text("Sourdough")).ColorSchemeDark().PaletteCyan()
	styles := schemeStyles(theme.Default, scope.Element().GetNode())
	own := `:scope[data-palette="cyan"]{`
	at := strings.Index(styles, own)
	if at < 0 {
		t.Fatalf("scheme styles do not give the scope its own palette:\n%s", styles)
	}
	if !strings.Contains(styles[at:], "--color-cyan-dark-") {
		t.Errorf("the scope's own palette is not the dark cyan one:\n%s", styles[at:])
	}
}
