package close_button

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestCloseButtonIsAGhostButtonLabelledClose(t *testing.T) {
	html := Root().Element().Render()
	for _, want := range []string{"<button", `aria-label="Close"`, `data-glyph="close"`, `data-variant="ghost"`, "data-icon-only"} {
		if !strings.Contains(html, want) {
			t.Errorf("close button lacks %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root().Variant(Outline).Size(SizeSm).Palette(ui.PaletteGray).CommandFor("settings").Command(CommandClose).Element().Render()
	short := Root().VariantOutline().SizeSmall().PaletteGray().CommandFor("settings").CommandClose().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, want := range []string{`data-variant="outline"`, `data-size="sm"`, `commandfor="settings"`, `command="close"`} {
		if !strings.Contains(short, want) {
			t.Errorf("missing %s:\n%s", want, short)
		}
	}
}

func TestLabelAndDisabled(t *testing.T) {
	html := Root().Label("Dismiss").Disabled().Element().Render()
	if !strings.Contains(html, `aria-label="Dismiss"`) || !strings.Contains(html, "disabled") {
		t.Errorf("close button lacks its label or disabled state:\n%s", html)
	}
}

func TestPageCSSIsValid(t *testing.T) {
	page := Root().Element()
	all := checkCSS(t, []string{components.PageStyles(theme.Default, page.GetNode())})
	if !strings.Contains(all, "gomix-button") {
		t.Errorf("page CSS lacks the button recipe:\n%s", all)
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
