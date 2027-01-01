package fieldset

import (
	"io"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func contact() *RootComponent {
	return Root(
		Legend(element.Text("Contact details")),
		HelperText(element.Text("We reply within a day.")),
		Content(element.Text("fields")),
		ErrorText(element.Text("Fill in every field.")),
	)
}

func TestFieldsetDescribesItselfWithItsTexts(t *testing.T) {
	html := contact().Id("contact").Element().Render()
	for _, want := range []string{"<fieldset", "<legend", `aria-describedby="contact-helper"`, `id="contact-helper"`, `id="contact-error"`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
}

func TestInvalidShowsTheErrorText(t *testing.T) {
	html := contact().Id("contact").Invalid().Element().Render()
	if !strings.Contains(html, `aria-describedby="contact-helper contact-error"`) || !strings.Contains(html, "data-invalid") {
		t.Errorf("invalid fieldset is not described by its error:\n%s", html)
	}
	if strings.Contains(html, "hidden") {
		t.Errorf("error text still hidden:\n%s", html)
	}
}

func TestDisabledUsesTheNativeAttribute(t *testing.T) {
	html := contact().Name("contact").Disabled().Element().Render()
	for _, want := range []string{"disabled", "data-disabled", `name="contact"`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := contact().Size(SizeLarge).Element().Render()
	short := contact().SizeLg().Element().Render()
	if long != short || !strings.Contains(short, `data-size="lg"`) {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	all := recipeCSS(t)
	for _, want := range []string{".gomix-fieldset__legend", ".gomix-fieldset__error-text", `[data-size="lg"]`} {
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
