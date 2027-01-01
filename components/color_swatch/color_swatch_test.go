package color_swatch

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestSwatchIsAnImageNamedAfterItsColour(t *testing.T) {
	html := Root("#3b82f6").Element().Render()
	for _, want := range []string{`role="img"`, `aria-label="#3b82f6"`, `data-value="#3b82f6"`, "gomix-color-swatch"} {
		if !strings.Contains(html, want) {
			t.Errorf("swatch lacks %s:\n%s", want, html)
		}
	}
	if style := Root("#3b82f6").Element().GetData("style-default"); !strings.Contains(style, "color:#3b82f6") {
		t.Errorf("swatch colour is not its text colour: %q", style)
	}
}

func TestLabelReplacesTheColourAsName(t *testing.T) {
	html := Root("#3b82f6").Label("Brand blue").Element().Render()
	if !strings.Contains(html, `aria-label="Brand blue"`) || strings.Contains(html, `aria-label="#3b82f6"`) {
		t.Errorf("label not applied:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root("red").Size(SizeLg).Shape(Circle).Element().Render()
	short := Root("red").SizeLarge().ShapeCircle().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-size="lg"`, `data-shape="circle"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
	if defaults := Root("red").Element().Render(); !strings.Contains(defaults, `data-size="md"`) || !strings.Contains(defaults, `data-shape="rounded"`) {
		t.Errorf("defaults not set:\n%s", defaults)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	rules := recipe.CSS(theme.Default)
	assertValidCSS(t, rules)
	all := strings.Join(rules, "\n")
	for _, want := range []string{"conic-gradient(", "background-size:8px", "::after", "background-color:currentColor", "inset 0 0 0 1px", "border-start-start-radius:50%"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}

func assertValidCSS(t *testing.T, rules []string) {
	t.Helper()
	for _, rule := range rules {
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
		if strings.Contains(rule, ":;") || strings.Contains(rule, ":}") {
			t.Errorf("empty declaration in %q", rule)
		}
	}
}
