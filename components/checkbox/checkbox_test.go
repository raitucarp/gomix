package checkbox

import (
	"io"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func toppings() *GroupComponent {
	return Group(
		Root(element.Text("Cheese")).Value("cheese"),
		Root(element.Text("Olives")).Value("olives"),
		Root(element.Text("Basil")).Value("basil"),
	)
}

func TestCheckboxIsALabelledNativeInput(t *testing.T) {
	html := Root(element.Text("Accept the terms")).Name("terms").Value("yes").Checked().Required().Element().Render()
	for _, want := range []string{"<label", `type="checkbox"`, `name="terms"`, `value="yes"`, "checked", "required", "Accept the terms", `data-glyph="check"`, `data-glyph="minus"`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
}

func TestIndeterminateAndReadOnlyUseTheCheckableScript(t *testing.T) {
	html := Root().Indeterminate().ReadOnly().Element().Render()
	for _, want := range []string{behavior.CheckableIndeterminateAttribute, behavior.CheckableReadOnlyAttribute, `aria-readonly="true"`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
}

func TestGroupNamesAndChecksItsItems(t *testing.T) {
	html := toppings().Name("toppings").DefaultValue("cheese", "basil").Element().Render()
	if strings.Count(html, `name="toppings"`) != 3 {
		t.Errorf("not every checkbox is named:\n%s", html)
	}
	if strings.Count(html, "checked") != 2 {
		t.Errorf("default values not checked:\n%s", html)
	}
	if !strings.Contains(html, `role="group"`) || !strings.Contains(html, `data-orientation="vertical"`) {
		t.Errorf("group lacks its role or orientation:\n%s", html)
	}
}

func TestGroupDisablesItsItems(t *testing.T) {
	html := toppings().Disabled().Element().Render()
	if strings.Count(html, "disabled") < 3 {
		t.Errorf("items not disabled:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root().Variant(Subtle).Size(SizeLarge).Palette(ui.PaletteGreen).Element().Render()
	short := Root().VariantSubtle().SizeLg().PaletteGreen().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	long = toppings().Orientation(ui.OrientationHorizontal).Element().Render()
	short = toppings().OrientationHorizontal().Element().Render()
	if long != short || !strings.Contains(short, `data-orientation="horizontal"`) {
		t.Errorf("group shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	all := recipeCSS(t)
	for _, want := range []string{":has(> :checked)", ":indeterminate", `[data-variant="outline"]`, ".gomix-checkbox__group"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}

// recipeCSS returns the recipe's CSS after checking that every rule parses
// and that no declaration is empty or carries a formatting error.
func recipeCSS(t *testing.T) string {
	t.Helper()
	rules := recipe.CSS(theme.Default)
	for _, rule := range rules {
		parser := css.NewParser(parse.NewInputString(rule), false)
		for {
			grammar, _, data := parser.Next()
			if grammar == css.ErrorGrammar {
				if err := parser.Err(); err != io.EOF {
					t.Errorf("invalid CSS %q: %v", rule, err)
				}
				break
			}
			if grammar != css.DeclarationGrammar && grammar != css.CustomPropertyGrammar {
				continue
			}
			text := ""
			for _, token := range parser.Values() {
				text += string(token.Data)
			}
			if strings.TrimSpace(text) == "" || strings.Contains(text, "%!") || strings.Contains(text, "pxpx") || strings.Contains(text, "<nil>") {
				t.Errorf("bad declaration %s: %q in %q", data, text, rule)
			}
		}
	}
	return strings.Join(rules, "\n")
}
