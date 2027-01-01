package radio_card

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

func plans() *GroupComponent {
	return Group(
		Root(Label(element.Text("Monthly")), Description(element.Text("$12 a month"))).Value("monthly"),
		Root(Label(element.Text("Yearly")), Addon(element.Text("Two months free"))).Value("yearly"),
	)
}

func TestCardsAreLabelsAroundRadiosSharingOneName(t *testing.T) {
	html := plans().Element().Render()
	if !strings.Contains(html, `role="radiogroup"`) || strings.Count(html, "<label") != 2 || strings.Count(html, `type="radio"`) != 2 {
		t.Errorf("not a group of radio cards:\n%s", html)
	}
	if strings.Count(html, `name="gomix-radio-card-`) != 2 {
		t.Errorf("radios do not share a default name:\n%s", html)
	}
}

func TestNameDefaultValueAndHideIndicator(t *testing.T) {
	html := plans().Name("plan").DefaultValue("yearly").HideIndicator().Element().Render()
	if strings.Count(html, `name="plan"`) != 2 || strings.Count(html, " checked") != 1 || strings.Count(html, " hidden") != 2 {
		t.Errorf("group options not applied:\n%s", html)
	}
}

func TestGroupStates(t *testing.T) {
	html := plans().Required().Disabled().ReadOnly().Invalid().Element().Render()
	for _, want := range []string{"required", "disabled", behavior.CheckableReadOnlyAttribute, `aria-invalid="true"`, `aria-readonly="true"`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := plans().Variant(Solid).Size(SizeLarge).Orientation(ui.OrientationVertical).Element().Render()
	short := plans().VariantSolid().SizeLg().OrientationVertical().Element().Render()
	if long != short || !strings.Contains(short, `data-variant="solid"`) {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	all := recipeCSS(t)
	for _, want := range []string{".gomix-radio-card__item:has(> :checked)", `[data-variant="surface"]`, ".gomix-radio-card__addon", "fill:currentColor"} {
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
