package spinner

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestSpinnerIsALabelledStatus(t *testing.T) {
	html := Root().Label("Loading orders").Element().Render()
	for _, want := range []string{`role="status"`, `aria-label="Loading orders"`, `class="gomix-spinner"`, `data-size="md"`} {
		if !strings.Contains(html, want) {
			t.Errorf("spinner lacks %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root().Size(SizeLg).Palette(ui.PaletteBlue).Element().Render()
	short := Root().SizeLarge().PaletteBlue().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	if !strings.Contains(short, `data-size="lg"`) || !strings.Contains(short, `data-palette="blue"`) {
		t.Errorf("missing size or palette:\n%s", short)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	all := checkCSS(t, recipe.CSS(theme.Default))
	for _, want := range []string{"animation:var(--animate-spin)", "border-bottom-color:transparent", "width:1em"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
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
