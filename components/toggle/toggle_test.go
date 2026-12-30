package toggle

import (
	"strings"
	"testing"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestToggleIsAPressButton(t *testing.T) {
	html := Root(RenderGlyph(GlyphStar)).Label("Favourite").Element().Render()
	for _, want := range []string{"<button", `type="button"`, `aria-pressed="false"`, `aria-label="Favourite"`, "gomix-toggle__icon"} {
		if !strings.Contains(html, want) {
			t.Errorf("toggle lacks %s:\n%s", want, html)
		}
	}
}

func TestBehaviourAttributes(t *testing.T) {
	html := Root(Text("Bold")).DefaultPressed().Element().Render()
	for _, want := range []string{`aria-pressed="true"`, `x-data="gomixToggle({&#34;pressed&#34;:true})"`, `x-bind="root"`, `x-modelable="pressed"`} {
		if !strings.Contains(html, want) {
			t.Errorf("toggle lacks %s:\n%s", want, html)
		}
	}
}

func TestScriptIsRegistered(t *testing.T) {
	if err := CheckScript(scripts, toggleData, toggleBinding); err != nil {
		t.Error(err)
	}
	script, err := Script()
	if err != nil || !strings.Contains(script, "gomixToggle") {
		t.Errorf("toggle script missing from the bundle (%v)", err)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root(Text("B")).Variant(Outline).Size(SizeLg).Palette(PalettePurple).Element().Render()
	short := Root(Text("B")).VariantOutline().SizeLarge().PalettePurple().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestDisabledToggleIsDisabled(t *testing.T) {
	if html := Root(Text("B")).Disabled().Element().Render(); !strings.Contains(html, " disabled") {
		t.Errorf("disabled toggle is not disabled:\n%s", html)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	all := checkCSS(t, recipe.CSS(ThemeDefault))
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
