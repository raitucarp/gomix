package listbox

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func languages() *RootComponent {
	return Root("languages",
		Item("go", "Go"),
		Item("rust", "Rust"),
		ItemGroup("Scripting",
			Item("python", "Python"),
			Item("ruby", "Ruby").Disabled(),
		),
	)
}

func TestListboxRendersOptionsWithRoles(t *testing.T) {
	html := languages().Label("Language").Element().Render()
	for _, want := range []string{
		`role="listbox"`, `tabindex="0"`, `aria-labelledby="gomix-listbox-languages-label"`,
		`role="option"`, `data-value="python"`, `role="group"`,
		`x-bind="list"`, `x-bind="option"`, `x-data="gomixListbox({})"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("listbox lacks %s:\n%s", want, html)
		}
	}
	if strings.Count(html, `role="option"`) != 4 {
		t.Errorf("expected four options:\n%s", html)
	}
	if !strings.Contains(html, `id="gomix-listbox-languages-option-3"`) {
		t.Errorf("options lack stable ids:\n%s", html)
	}
}

func TestDefaultValueIsRenderedAndPassedToTheEngine(t *testing.T) {
	html := languages().DefaultValue("rust").Element().Render()
	if !strings.Contains(html, `gomixListbox({&#34;value&#34;:&#34;rust&#34;})`) {
		t.Errorf("engine does not start with the value:\n%s", html)
	}
	if strings.Count(html, `aria-selected="true"`) != 1 || !strings.Contains(html, `data-value="rust" data-label="Rust" aria-selected="true"`) {
		t.Errorf("rust is not rendered selected:\n%s", html)
	}
}

func TestMultipleSubmitsEveryValue(t *testing.T) {
	html := languages().DefaultValue("go", "python").Multiple().Element().Render()
	for _, want := range []string{
		`aria-multiselectable="true"`, `&#34;multiple&#34;:true`,
		`<input type="hidden" name="languages" value="go"/>`,
		`<input type="hidden" name="languages" value="python"/>`,
		`x-bind="hiddenInputs"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("multiple listbox lacks %s:\n%s", want, html)
		}
	}
}

func TestLayoutOptions(t *testing.T) {
	html := languages().Horizontal().Element().Render()
	if !strings.Contains(html, `aria-orientation="horizontal"`) || !strings.Contains(html, `data-orientation="horizontal"`) {
		t.Errorf("horizontal listbox lacks its orientation:\n%s", html)
	}
	grid := languages().Columns(3).Element().Render()
	if !strings.Contains(grid, `data-layout="grid"`) || !strings.Contains(grid, `&#34;columns&#34;:3`) {
		t.Errorf("grid listbox lacks its columns:\n%s", grid)
	}
}

func TestDisabledListboxLeavesTheFocusOrder(t *testing.T) {
	html := languages().Disabled().Element().Render()
	for _, want := range []string{`aria-disabled="true"`, `tabindex="-1"`, "data-disabled"} {
		if !strings.Contains(html, want) {
			t.Errorf("disabled listbox lacks %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := languages().Variant(Solid).Size(SizeLg).Palette(PaletteGreen).Element().Render()
	short := languages().VariantSolid().SizeLarge().PaletteGreen().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-variant="solid"`, `data-size="lg"`, `data-palette="green"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestScriptDefinesTheEngineAndItsBindings(t *testing.T) {
	content, err := fs.ReadFile(scripts, "scripts/gomixListbox.js")
	if err != nil {
		t.Fatal(err)
	}
	source := string(content)
	if !strings.Contains(source, "function "+listboxData.Name()+"(") ||
		!strings.Contains(source, `Alpine.data("`+listboxData.Name()+`", `+listboxData.Name()+`)`) {
		t.Errorf("script does not define and register %s", listboxData.Name())
	}
	for _, binding := range []RegisteredBinding{listBinding, optionBinding, hiddenInputsBinding} {
		if !regexp.MustCompile(`(?m)^\s+` + binding.Name() + `: \{`).MatchString(source) {
			t.Errorf("script does not define the %s binding", binding.Name())
		}
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	for _, rule := range recipe.CSS(ThemeDefault) {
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
				break
			}
		}
	}
	all := strings.Join(recipe.CSS(ThemeDefault), "\n")
	for _, want := range []string{".gomix-listbox__item", `[data-variant="solid"]`, "[data-highlighted]"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}
