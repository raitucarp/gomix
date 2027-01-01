package checkbox_card

import (
	"io"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func addons() *GroupComponent {
	return Group(
		Root(Label(element.Text("Analytics")), Description(element.Text("Visitors"))).Value("analytics"),
		Root(Label(element.Text("Backups")), Addon(element.Text("$4 a month"))).Value("backups"),
	)
}

func TestCardIsALabelAroundANativeCheckbox(t *testing.T) {
	html := Root(Label(element.Text("Analytics"))).Name("addons").Value("analytics").Element().Render()
	for _, want := range []string{"<label", `type="checkbox"`, `name="addons"`, `value="analytics"`, "gomix-checkbox-card__label", `data-glyph="check"`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
}

func TestAddonGoesBelowTheContent(t *testing.T) {
	html := addons().Element().Render()
	if !strings.Contains(html, "gomix-checkbox-card__addon") || strings.Index(html, "$4 a month") < strings.Index(html, "Backups") {
		t.Errorf("addon is not after the content:\n%s", html)
	}
}

func TestHideIndicatorHidesTheCheck(t *testing.T) {
	html := Root().HideIndicator().Element().Render()
	if !strings.Contains(html, "hidden") {
		t.Errorf("indicator not hidden:\n%s", html)
	}
}

func TestGroupNamesChecksAndDisables(t *testing.T) {
	html := addons().Name("addons").DefaultValue("backups").Disabled().Element().Render()
	if strings.Count(html, `name="addons"`) != 2 || strings.Count(html, " checked") != 1 || strings.Count(html, " disabled") != 2 {
		t.Errorf("group options not passed to its cards:\n%s", html)
	}
}

func TestReadOnlyUsesTheCheckableScript(t *testing.T) {
	html := Root().ReadOnly().Element().Render()
	if !strings.Contains(html, behavior.CheckableReadOnlyAttribute) {
		t.Errorf("read-only guard missing:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root().Variant(Surface).Size(SizeSmall).Element().Render()
	short := Root().VariantSurface().SizeSm().Element().Render()
	if long != short || !strings.Contains(short, `data-variant="surface"`) {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	all := recipeCSS(t)
	for _, want := range []string{":has(> :checked)", `[data-variant="solid"]`, ".gomix-checkbox-card__addon", ".gomix-checkbox-card__group"} {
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
