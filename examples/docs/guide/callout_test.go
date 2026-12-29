package guide

import (
	"strings"
	"testing"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestCalloutIsANoteWithAHiddenIcon(t *testing.T) {
	html := Callout("Tip", Text("Save often.")).Element().Render()
	for _, want := range []string{`role="note"`, `data-scope="guide-callout"`, `data-part="title"`, `aria-hidden="true"`} {
		if !strings.Contains(html, want) {
			t.Errorf("callout lacks %s:\n%s", want, html)
		}
	}
}

func TestCalloutOptionsSetVariantAttributes(t *testing.T) {
	html := Callout("Tip").Variant(CalloutSolid).Size(CalloutSizeLarge).Palette(PaletteGreen).Element().Render()
	for _, want := range []string{`data-variant="solid"`, `data-size="lg"`, `data-palette="green"`} {
		if !strings.Contains(html, want) {
			t.Errorf("callout lacks %s:\n%s", want, html)
		}
	}
}

func TestCalloutRecipeCSSIsValid(t *testing.T) {
	rules := calloutRecipe.CSS(ThemeDefault)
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
	all := strings.Join(rules, "\n")
	for _, want := range []string{".gomix-guide-callout__icon", `[data-variant="solid"]`, `[data-size="lg"]`} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}
