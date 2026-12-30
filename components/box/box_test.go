package box

import (
	"strings"
	"testing"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestBoxHoldsItsChildren(t *testing.T) {
	html := Root(Text("Two bedrooms"), Text("One bathroom")).Element().Render()
	for _, want := range []string{`<div class="gomix-box"`, `data-scope="box"`, `data-part="root"`, "Two bedrooms", "One bathroom"} {
		if !strings.Contains(html, want) {
			t.Errorf("box lacks %s:\n%s", want, html)
		}
	}
}

func TestAsRendersAnotherElement(t *testing.T) {
	cases := map[Tag]string{Section: "<section", Sidebar: "<aside", Navigation: "<nav", Inline: "<span", Main: "<main"}
	for tag, want := range cases {
		if html := Root().As(tag).Element().Render(); !strings.HasPrefix(html, want) {
			t.Errorf("As(%s) renders %s", tag, html)
		}
	}
}

func TestShortcutsSetTheSameElementAsOptions(t *testing.T) {
	long := Root(Text("Listing")).As(Article).Element().Render()
	short := Root(Text("Listing")).AsArticle().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestStyleAppliesUtilities(t *testing.T) {
	html := Root().Style(Px(4), RoundedLg()).Element().Render()
	if !strings.Contains(html, "data-style-default=") || !strings.Contains(html, "padding") {
		t.Errorf("box lacks its utility styles:\n%s", html)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	for _, rule := range recipe.CSS(ThemeDefault) {
		assertValidCSS(t, rule)
	}
}

func assertValidCSS(t *testing.T, rule string) {
	t.Helper()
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
