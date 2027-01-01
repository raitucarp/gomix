package empty_state

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func cart() *RootComponent {
	return Root(
		Indicator(ui.RenderGlyph(ui.GlyphSearch)),
		Title(element.Text("Your cart is empty")),
		Description(element.Text("Browse the shop to add items.")),
		Actions(element.Span(element.Text("Shop"))),
	)
}

func TestEmptyStateStacksItsParts(t *testing.T) {
	html := cart().Element().Render()
	for _, want := range []string{"gomix-empty-state__content", "gomix-empty-state__indicator", `aria-hidden="true"`, "<h3", "gomix-empty-state__title", "<p", "gomix-empty-state__description", "gomix-empty-state__actions"} {
		if !strings.Contains(html, want) {
			t.Errorf("empty state lacks %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	if long, short := cart().Size(SizeSm).Element().Render(), cart().SizeSmall().Element().Render(); long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	checkCSS(t, recipe.CSS(theme.Default))
}

// checkCSS fails on any rule that does not parse or holds an empty
// declaration, and returns the rules joined.
func checkCSS(t *testing.T, rules []string) string {
	t.Helper()
	for _, rule := range rules {
		if strings.Contains(rule, "pxpx") || strings.Contains(rule, "%!") || strings.Contains(rule, "infinity+") || strings.Contains(rule, "no-wrap") {
			t.Errorf("malformed value in %q", rule)
		}
		lexer := css.NewParser(parse.NewInputString(rule), false)
		for {
			grammar, _, data := lexer.Next()
			if grammar == css.ErrorGrammar {
				if err := lexer.Err(); err != nil && err.Error() != "EOF" {
					t.Errorf("invalid CSS %q: %v", rule, err)
				}
				break
			}
			if grammar == css.DeclarationGrammar && len(lexer.Values()) == 0 {
				t.Errorf("empty declaration %s in %q", data, rule)
			}
		}
	}
	return strings.Join(rules, "\n")
}
