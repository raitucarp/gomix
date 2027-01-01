package progress_circle

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestCircleIsALabelledProgressbarWithARing(t *testing.T) {
	html := Root(ValueText(), Label(element.Text("Uploading"))).Value(70).Element().Render()
	for _, want := range []string{`role="progressbar"`, `aria-valuenow="70"`, `aria-valuemin="0"`, `aria-valuemax="100"`, `aria-labelledby="gomix-progress-circle-`,
		"<svg", `viewBox="0 0 100 100"`, "<circle", `pathLength="100"`, `stroke-dasharray="70 100"`, ">70%<"} {
		if !strings.Contains(html, want) {
			t.Errorf("progress circle lacks %s:\n%s", want, html)
		}
	}
}

func TestIndeterminateCircleSpinsWithoutAValue(t *testing.T) {
	html := Root(ValueText()).AriaLabel("Loading").Element().Render()
	if !strings.Contains(html, `data-state="indeterminate"`) || strings.Contains(html, "aria-valuenow") || strings.Contains(html, "%<") {
		t.Errorf("circle without a value is not indeterminate:\n%s", html)
	}
}

func TestValueIsClampedAndRounded(t *testing.T) {
	html := Root(ValueText()).Max(3).Value(4).Rounded().Element().Render()
	for _, want := range []string{`stroke-dasharray="100 100"`, `data-state="complete"`, `stroke-linecap="round"`, ">100%<"} {
		if !strings.Contains(html, want) {
			t.Errorf("circle lacks %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root().Value(5).Size(SizeXl).Palette(ui.PalettePink).Element().Render()
	short := Root().Value(5).SizeExtraLarge().PalettePink().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	all := checkCSS(t, recipe.CSS(theme.Default))
	if !strings.Contains(all, "stroke-width") || !strings.Contains(all, "animation:var(--animate-spin)") {
		t.Errorf("recipe lacks ring widths or spin:\n%s", all)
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
