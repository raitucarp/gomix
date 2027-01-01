package textarea

import (
	"io"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestTextareaIsANativeTextarea(t *testing.T) {
	html := Root().Name("message").Placeholder("Your message").Rows(4).MaxLength(500).Value("Hello").Element().Render()
	for _, want := range []string{"<textarea", `name="message"`, `rows="4"`, `maxlength="500"`, ">Hello</textarea>", "gomix-textarea"} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
}

func TestAutoresizeMarksTheTextarea(t *testing.T) {
	html := Root().Autoresize().Element().Render()
	if !strings.Contains(html, autoresizeAttribute) {
		t.Errorf("autoresize attribute missing:\n%s", html)
	}
}

func TestAutoresizeFallbackIsBundled(t *testing.T) {
	script, err := scripts.ReadFile("scripts/gomixAutoresize.js")
	if err != nil || !strings.Contains(string(script), autoresizeAttribute) {
		t.Errorf("fallback script missing or not keyed on %s: %v", autoresizeAttribute, err)
	}
}

func TestStatesUseNativeAttributes(t *testing.T) {
	html := Root().Required().ReadOnly().Disabled().Invalid().Element().Render()
	for _, want := range []string{"required", "readonly", "disabled", `aria-invalid="true"`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root().Variant(Flushed).Size(SizeSmall).Resize(None).Element().Render()
	short := Root().VariantFlushed().SizeSm().ResizeNone().Element().Render()
	if long != short || !strings.Contains(short, `data-resize="none"`) {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	all := recipeCSS(t)
	for _, want := range []string{"[data-autoresize]", "[data-resize=none]", "resize:none", `[data-variant="subtle"]`} {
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
