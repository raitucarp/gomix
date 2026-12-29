package absolute_center

import (
	"strings"
	"testing"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestAbsoluteCenterCentresBothWaysByDefault(t *testing.T) {
	html := Root(Text("Sold out")).Element().Render()
	for _, want := range []string{`class="gomix-absolute-center"`, `data-axis="both"`, "Sold out"} {
		if !strings.Contains(html, want) {
			t.Errorf("absolute center lacks %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	for _, axis := range []Axis{AxisHorizontal, AxisVertical, AxisBoth} {
		long := Root().Axis(axis).Element().Render()
		short := map[Axis]*RootComponent{
			AxisHorizontal: Root().AxisHorizontal(),
			AxisVertical:   Root().AxisVertical(),
			AxisBoth:       Root().AxisBoth(),
		}[axis].Element().Render()
		if long != short || !strings.Contains(short, `data-axis="`+string(axis)+`"`) {
			t.Errorf("shortcut for %s differs:\n%s\n%s", axis, long, short)
		}
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	all := strings.Join(recipe.CSS(ThemeDefault), "\n")
	for _, rule := range recipe.CSS(ThemeDefault) {
		assertValidCSS(t, rule)
	}
	for _, want := range []string{"position:absolute", "margin-inline:auto", "margin-block:auto", "width:fit-content"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}

func assertValidCSS(t *testing.T, rule string) {
	t.Helper()
	if strings.Contains(rule, ":;") || strings.Contains(rule, ":}") {
		t.Errorf("empty declaration in %q", rule)
	}
	lexer := css.NewParser(parse.NewInputString(rule), false)
	for {
		grammar, _, _ := lexer.Next()
		if grammar == css.ErrorGrammar {
			if err := lexer.Err(); err != nil && err.Error() != "EOF" {
				t.Errorf("invalid CSS %q: %v", rule, err)
			}
			return
		}
	}
}
