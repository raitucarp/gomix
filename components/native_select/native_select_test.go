package native_select

import (
	"io"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func countries() *RootComponent {
	return Root(
		Option("nl", element.Text("Netherlands")),
		OptionGroup("Asia",
			Option("id", element.Text("Indonesia")),
			Option("jp", element.Text("Japan")).Disabled(),
		),
	)
}

func TestSelectIsNativeWithAnIndicator(t *testing.T) {
	html := countries().Name("country").Required().Element().Render()
	for _, want := range []string{"<select", `name="country"`, "required", `value="nl">Netherlands</option>`, `label="Asia">`, `data-glyph="chevron-down"`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
}

func TestPlaceholderIsTheFirstEmptyChoice(t *testing.T) {
	html := countries().Placeholder("Choose a country").Element().Render()
	first := strings.Index(html, "<option")
	if first < 0 || !strings.HasPrefix(html[first:], `<option value="" disabled="" selected="">Choose a country</option>`) {
		t.Errorf("placeholder is not the first choice:\n%s", html)
	}
}

func TestDefaultValueSelectsOneOption(t *testing.T) {
	html := countries().Placeholder("Choose").DefaultValue("id").Element().Render()
	if strings.Count(html, "selected") != 1 || !strings.Contains(html, `value="id" selected="">`) {
		t.Errorf("wrong option selected:\n%s", html)
	}
}

func TestStates(t *testing.T) {
	html := countries().Disabled().Invalid().Element().Render()
	for _, want := range []string{"disabled", "data-disabled", `aria-invalid="true"`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := countries().Variant(Subtle).Size(SizeExtraLarge).Element().Render()
	short := countries().VariantSubtle().SizeXl().Element().Render()
	if long != short || !strings.Contains(short, `data-size="xl"`) {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	all := recipeCSS(t)
	for _, want := range []string{"appearance:none", ".gomix-native-select__indicator", `[data-variant="ghost"]`, "pointer-events:none"} {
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

// Options carry the theme's surface and ink, so the open list follows a
// dark theme in browsers that draw it on white otherwise.
func TestOptionsCarryTheThemeColours(t *testing.T) {
	html := Root(OptionGroup("Fruit", Option("apple", element.Text("Apple")))).Element().Render()
	for _, want := range []string{`<option class="gomix-native-select__option"`, `<optgroup class="gomix-native-select__option-group"`} {
		if !strings.Contains(html, want) {
			t.Errorf("select lacks %s:\n%s", want, html)
		}
	}
	css := strings.Join(recipe.CSS(theme.Default), "\n")
	if !strings.Contains(css, ".gomix-native-select__option") || !strings.Contains(css, "background-color") {
		t.Errorf("no option rule in:\n%s", css)
	}
}
