package alert

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func payment() *RootComponent {
	return Root(Title(element.Text("Payment failed")), Description(element.Text("Your card was declined.")))
}

func TestAlertHasIndicatorTitleAndDescription(t *testing.T) {
	html := payment().Element().Render()
	for _, want := range []string{`role="status"`, `data-status="info"`, `data-palette="blue"`, "gomix-alert__indicator", `data-glyph="info"`, "gomix-alert__title", "gomix-alert__description"} {
		if !strings.Contains(html, want) {
			t.Errorf("alert lacks %s:\n%s", want, html)
		}
	}
}

func TestStatusSetsRoleGlyphAndPalette(t *testing.T) {
	html := payment().StatusError().Element().Render()
	for _, want := range []string{`role="alert"`, `data-glyph="error"`, `data-palette="red"`} {
		if !strings.Contains(html, want) {
			t.Errorf("error alert lacks %s:\n%s", want, html)
		}
	}
	if html := payment().Palette(ui.PalettePurple).StatusSuccess().Element().Render(); !strings.Contains(html, `data-palette="purple"`) {
		t.Errorf("status overrode the chosen palette:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := payment().Status(StatusWarning).Variant(Solid).Size(SizeLg).Element().Render()
	short := payment().StatusWarning().VariantSolid().SizeLarge().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestIconAndClosable(t *testing.T) {
	html := payment().Icon(ui.RenderGlyph(ui.GlyphStar)).StatusError().Closable("Dismiss").Element().Render()
	if !strings.Contains(html, `data-glyph="star"`) || strings.Contains(html, `data-glyph="error"`) {
		t.Errorf("custom icon was replaced:\n%s", html)
	}
	for _, want := range []string{"data-alert-close", `aria-label="Dismiss"`, "gomix-alert__close-area"} {
		if !strings.Contains(html, want) {
			t.Errorf("closable alert lacks %s:\n%s", want, html)
		}
	}
	if script, err := behavior.Script(); err != nil || !strings.Contains(script, "data-alert-close") {
		t.Errorf("alert script missing from the bundle (%v)", err)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	all := checkCSS(t, recipe.CSS(theme.Default))
	if !strings.Contains(all, ".gomix-alert:is([hidden]){display:none") {
		t.Errorf("a closed alert stays visible:\n%s", all)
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
