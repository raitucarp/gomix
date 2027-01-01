package radio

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

func sizes() *GroupComponent {
	return Group(
		Root(element.Text("Small")).Value("small"),
		Root(element.Text("Medium")).Value("medium"),
		Root(element.Text("Large")).Value("large").Disabled(),
	)
}

func TestItemsAreNativeRadiosSharingOneName(t *testing.T) {
	html := sizes().Element().Render()
	if !strings.Contains(html, `role="radiogroup"`) || strings.Count(html, `type="radio"`) != 3 {
		t.Errorf("not a radio group:\n%s", html)
	}
	if strings.Count(html, `name="gomix-radio-`) != 3 {
		t.Errorf("radios do not share a default name:\n%s", html)
	}
	if html != sizes().Element().Render() {
		t.Error("default name changes between renders")
	}
}

func TestNameAndDefaultValue(t *testing.T) {
	html := sizes().Name("size").DefaultValue("medium").Element().Render()
	if strings.Count(html, `name="size"`) != 3 || strings.Count(html, " checked") != 1 {
		t.Errorf("name or default value not applied:\n%s", html)
	}
	checked := html[strings.Index(html, `value="medium"`)-80:]
	if !strings.Contains(checked[:200], "checked") {
		t.Errorf("wrong radio checked:\n%s", html)
	}
}

func TestGroupStates(t *testing.T) {
	html := sizes().Required().ReadOnly().Invalid().Element().Render()
	for _, want := range []string{"required", behavior.CheckableReadOnlyAttribute, `aria-readonly="true"`, `aria-invalid="true"`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := sizes().Variant(Outline).Size(SizeLarge).Orientation(ui.OrientationHorizontal).Element().Render()
	short := sizes().VariantOutline().SizeLg().OrientationHorizontal().Element().Render()
	if long != short || !strings.Contains(short, `data-orientation="horizontal"`) {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	all := recipeCSS(t)
	for _, want := range []string{":has(> :checked)", `[data-variant="subtle"]`, ".gomix-radio__indicator", "fill:currentColor"} {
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
