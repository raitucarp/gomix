package bleed

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestBleedHoldsItsChildren(t *testing.T) {
	html := Root(element.Text("cover")).Element().Render()
	for _, want := range []string{`class="gomix-bleed"`, `data-scope="bleed"`, "cover"} {
		if !strings.Contains(html, want) {
			t.Errorf("bleed lacks %s:\n%s", want, html)
		}
	}
}

func TestEdgesAreNegativeMargins(t *testing.T) {
	cases := map[string]*RootComponent{
		"margin-inline:calc(var(--spacing) * -6)":       Root().Inline(6),
		"margin-block:calc(var(--spacing) * -4)":        Root().Block(4),
		"margin-inline-start:calc(var(--spacing) * -2)": Root().InlineStart(2),
		"margin-inline-end:calc(var(--spacing) * -3)":   Root().InlineEnd(3),
		"margin-top:calc(var(--spacing) * -5)":          Root().BlockStart(5),
		"margin-bottom:calc(var(--spacing) * -1)":       Root().BlockEnd(1),
	}
	for want, bleed := range cases {
		if style := bleed.Element().GetData("style-default"); style != want {
			t.Errorf("got %q, want %q", style, want)
		}
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	for _, rule := range recipe.CSS(theme.Default) {
		lexer := css.NewParser(parse.NewInputString(rule), false)
		for {
			grammar, _, _ := lexer.Next()
			if grammar == css.ErrorGrammar {
				if err := lexer.Err(); err != nil && err.Error() != "EOF" {
					t.Errorf("invalid CSS %q: %v", rule, err)
				}
				break
			}
		}
	}
}
