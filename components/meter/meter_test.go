package meter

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

func TestMeterIsANativeLabelledMeterElement(t *testing.T) {
	html := Root(Label(element.Text("Disk")), ValueText()).Value(60).Low(50).High(80).Optimum(20).Element().Render()
	for _, want := range []string{"<meter", `min="0"`, `max="100"`, `value="60"`, `low="50"`, `high="80"`, `optimum="20"`, `aria-labelledby="gomix-meter-`, ">60%<"} {
		if !strings.Contains(html, want) {
			t.Errorf("meter lacks %s:\n%s", want, html)
		}
	}
}

func TestRangeAndCustomValueText(t *testing.T) {
	html := Root(ValueText(element.Text("3 GB"))).Min(0).Max(8).Value(3).AriaLabel("Memory").Element().Render()
	for _, want := range []string{`max="8"`, `value="3"`, ">3 GB<", `aria-label="Memory"`} {
		if !strings.Contains(html, want) {
			t.Errorf("meter lacks %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root().Value(1).Variant(Subtle).Size(SizeSm).Palette(ui.PaletteOrange).Element().Render()
	short := Root().Value(1).VariantSubtle().SizeSmall().PaletteOrange().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	checkCSS(t, recipe.CSS(theme.Default))
	if all := pageCSS(t, Root().Value(1)); !strings.Contains(all, "::-webkit-meter-optimum-value") {
		t.Errorf("page CSS lacks the gauge stylesheet")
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
