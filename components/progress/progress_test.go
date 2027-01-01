package progress

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestProgressIsANativeLabelledProgressElement(t *testing.T) {
	html := Root(Label(element.Text("Uploading")), ValueText()).Value(30).Element().Render()
	for _, want := range []string{"<progress", `max="100"`, `value="30"`, `aria-labelledby="gomix-progress-`, `data-state="loading"`, ">30%<", "gomix-progress__label"} {
		if !strings.Contains(html, want) {
			t.Errorf("progress lacks %s:\n%s", want, html)
		}
	}
}

func TestStates(t *testing.T) {
	if html := Root().AriaLabel("Loading").Element().Render(); !strings.Contains(html, `data-state="indeterminate"`) || strings.Contains(html, "value=") || !strings.Contains(html, `aria-label="Loading"`) {
		t.Errorf("progress without a value is not indeterminate:\n%s", html)
	}
	if html := Root(ValueText()).Max(4).Value(4).Element().Render(); !strings.Contains(html, `data-state="complete"`) || !strings.Contains(html, ">100%<") {
		t.Errorf("finished progress is not complete:\n%s", html)
	}
	if html := Root(ValueText(element.Text("3 of 4"))).Max(4).Value(3).Element().Render(); !strings.Contains(html, ">3 of 4<") || strings.Contains(html, "75%") {
		t.Errorf("custom value text was replaced:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root().Value(10).Variant(Subtle).Size(SizeLg).Shape(ShapeFull).Palette(ui.PaletteGreen).Animated().Element().Render()
	short := Root().Value(10).VariantSubtle().SizeLarge().ShapeFull().PaletteGreen().Animated().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, want := range []string{`data-shape="full"`, `data-striped="true"`, `data-animated="true"`} {
		if !strings.Contains(short, want) {
			t.Errorf("missing %s:\n%s", want, short)
		}
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	checkCSS(t, recipe.CSS(theme.Default))
	all := pageCSS(t, Root().Value(50).Striped())
	for _, want := range []string{"::-webkit-progress-value", "@keyframes gomix-progress-stripes"} {
		if !strings.Contains(all, want) {
			t.Errorf("page CSS lacks %s", want)
		}
	}
}

// pageCSS is every rule a page holding component gets.
func pageCSS(t *testing.T, component components.IsComponent) string {
	t.Helper()
	return checkCSS(t, []string{components.PageStyles(theme.Default, component.Element().GetNode())})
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
