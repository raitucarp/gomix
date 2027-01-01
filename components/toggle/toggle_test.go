package toggle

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

func TestToggleIsAPressButton(t *testing.T) {
	html := Root(ui.RenderGlyph(ui.GlyphStar)).Label("Favourite").Element().Render()
	for _, want := range []string{"<button", `type="button"`, `aria-pressed="false"`, `aria-label="Favourite"`, "gomix-toggle__icon"} {
		if !strings.Contains(html, want) {
			t.Errorf("toggle lacks %s:\n%s", want, html)
		}
	}
}

func TestBehaviourAttributes(t *testing.T) {
	html := Root(element.Text("Bold")).DefaultPressed().Element().Render()
	for _, want := range []string{`aria-pressed="true"`, `x-data="gomixToggle({&#34;pressed&#34;:true})"`, `x-bind="root"`, `x-modelable="pressed"`} {
		if !strings.Contains(html, want) {
			t.Errorf("toggle lacks %s:\n%s", want, html)
		}
	}
}

func TestScriptIsRegistered(t *testing.T) {
	if err := behavior.CheckScript(scripts, toggleData, toggleBinding); err != nil {
		t.Error(err)
	}
	script, err := behavior.Script()
	if err != nil || !strings.Contains(script, "gomixToggle") {
		t.Errorf("toggle script missing from the bundle (%v)", err)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root(element.Text("B")).Variant(Outline).Size(SizeLg).Palette(ui.PalettePurple).Element().Render()
	short := Root(element.Text("B")).VariantOutline().SizeLarge().PalettePurple().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestDisabledToggleIsDisabled(t *testing.T) {
	if html := Root(element.Text("B")).Disabled().Element().Render(); !strings.Contains(html, " disabled") {
		t.Errorf("disabled toggle is not disabled:\n%s", html)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	all := checkCSS(t, recipe.CSS(theme.Default))
	if !strings.Contains(all, "aria-pressed=true") {
		t.Errorf("recipe has no pressed state:\n%s", all)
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
