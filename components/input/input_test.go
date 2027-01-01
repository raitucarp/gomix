package input

import (
	"io"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestInputIsANativeTextInput(t *testing.T) {
	html := Root().Type(TypeEmail).Name("email").Placeholder("you@example.com").AutoComplete("email").Required().Element().Render()
	for _, want := range []string{"<input", `type="email"`, `name="email"`, `placeholder="you@example.com"`, `autocomplete="email"`, "required", "gomix-input"} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
}

func TestInvalidIsAnnounced(t *testing.T) {
	html := Root().Invalid().Element().Render()
	if !strings.Contains(html, `aria-invalid="true"`) || !strings.Contains(html, "data-invalid") {
		t.Errorf("invalid input not announced:\n%s", html)
	}
}

func TestGroupPlacesAddonsAndElements(t *testing.T) {
	html := Group(
		Addon(element.Text("https://")),
		StartElement(element.Text("@")),
		Root(),
		EndElement(element.Text("kg")),
		Addon(element.Text(".com")),
	).Element().Render()
	for _, want := range []string{
		"gomix-input__group", "gomix-input__control", `data-side="start"`, `data-side="end"`,
		"data-start-element", "data-end-element", "data-attached-start", "data-attached-end",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
	if strings.Index(html, "https://") > strings.Index(html, "<input") || strings.Index(html, ".com") < strings.Index(html, "<input") {
		t.Errorf("addons are out of order:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root().Variant(Subtle).Size(SizeLarge).Type(TypePassword).Element().Render()
	short := Root().VariantSubtle().SizeLg().TypePassword().Element().Render()
	if long != short || !strings.Contains(short, `data-variant="subtle"`) || !strings.Contains(short, `data-size="lg"`) {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	all := recipeCSS(t)
	for _, want := range []string{`[data-variant="flushed"]`, ".gomix-input__addon", ".gomix-input__start-element", ":not(:has(button, a))", "border-bottom-width:1px"} {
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
