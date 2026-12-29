package selectbox

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func frameworks() *RootComponent {
	return Root("framework",
		Item("react", "React"),
		Item("vue", "Vue"),
		ItemGroup("Server",
			Item("go", "Go templates"),
			Item("rails", "Rails").Disabled(),
		),
	)
}

func TestNativeSelectHoldsTheValueAndOptions(t *testing.T) {
	html := frameworks().Label("Framework").Placeholder("Choose").DefaultValue("vue").Element().Render()
	for _, want := range []string{
		`<select name="framework"`, `id="gomix-select-framework"`,
		`<option value="" disabled="" hidden="">Choose</option>`,
		`<option value="vue" class="gomix-select__native-option" data-scope="select" data-part="native-option" selected="">Vue</option>`,
		`<optgroup label="Server">`, `data-part="native-option" disabled="">Rails</option>`,
		`<label for="gomix-select-framework"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("select lacks %s:\n%s", want, html)
		}
	}
}

func TestPlaceholderIsChosenUntilAValueIs(t *testing.T) {
	html := frameworks().Placeholder("Choose").Element().Render()
	if !strings.Contains(html, `<option value="" disabled="" hidden="" selected="">Choose</option>`) {
		t.Errorf("placeholder not selected:\n%s", html)
	}
	if !strings.Contains(html, `data-placeholder-shown=""`) {
		t.Errorf("value text does not show the placeholder:\n%s", html)
	}
}

func TestScriptedPickerMirrorsTheItems(t *testing.T) {
	html := frameworks().Label("Framework").DefaultValue("go").Element().Render()
	for _, want := range []string{
		`role="combobox"`, `aria-haspopup="listbox"`, `aria-expanded="false"`,
		`aria-controls="gomix-select-framework-content"`, `aria-labelledby="gomix-select-framework-label"`,
		`popover="manual"`, `role="listbox"`, `role="group"`,
		`id="gomix-select-framework-option-2"`, `data-value="go" data-label="Go templates" aria-selected="true"`,
		`x-bind="trigger"`, `x-bind="native"`, `x-bind="content"`, `x-bind="option"`, `x-bind="valueText"`,
		`>Go templates</span>`, `$gomixAnchor(&#34;bottom-start&#34;, &#34;gomix-select-framework-control&#34;)`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("scripted picker lacks %s:\n%s", want, html)
		}
	}
}

func TestMultipleAndRichItemsUseTheScriptedPicker(t *testing.T) {
	multiple := frameworks().Multiple().DefaultValue("react", "vue").Element().Render()
	for _, want := range []string{`multiple=""`, `aria-multiselectable="true"`, `&#34;multiple&#34;:true`, `&#34;value&#34;:[&#34;react&#34;,&#34;vue&#34;]`, ">React, Vue</span>"} {
		if !strings.Contains(multiple, want) {
			t.Errorf("multiple select lacks %s:\n%s", want, multiple)
		}
	}
	rich := Root("plan", Item("pro", "Pro").Description("For teams")).Element().Render()
	if !strings.Contains(rich, `&#34;custom&#34;:true`) || !strings.Contains(rich, "For teams") {
		t.Errorf("a described item does not force the scripted picker:\n%s", rich)
	}
}

func TestClearTriggerHidesWithoutAValue(t *testing.T) {
	empty := frameworks().Clearable().Element().Render()
	if !strings.Contains(empty, `aria-label="Clear selection" x-bind="clearTrigger" hidden=""`) {
		t.Errorf("clear trigger shown without a value:\n%s", empty)
	}
	chosen := frameworks().Clearable().DefaultValue("react").Element().Render()
	if strings.Contains(chosen, `x-bind="clearTrigger" hidden=""`) {
		t.Errorf("clear trigger hidden with a value:\n%s", chosen)
	}
}

func TestStatesReachTheNativeSelect(t *testing.T) {
	html := frameworks().Disabled().Invalid().Required().Element().Render()
	for _, want := range []string{"data-disabled", `disabled=""`, `aria-invalid="true"`, `required=""`, "data-invalid"} {
		if !strings.Contains(html, want) {
			t.Errorf("select lacks %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := frameworks().Variant(Subtle).Size(SizeLg).Palette(PaletteTeal).Placement(TopStart).Element().Render()
	short := frameworks().VariantSubtle().SizeLarge().PaletteTeal().PlacementTopStart().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-variant="subtle"`, `data-size="lg"`, `data-palette="teal"`, `data-placement="top-start"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestScriptDefinesTheBehaviourAndItsBindings(t *testing.T) {
	content, err := fs.ReadFile(scripts, "scripts/gomixSelect.js")
	if err != nil {
		t.Fatal(err)
	}
	source := string(content)
	if !strings.Contains(source, "function "+selectData.Name()+"(") ||
		!strings.Contains(source, `Alpine.data("`+selectData.Name()+`", `+selectData.Name()+`)`) {
		t.Errorf("script does not define and register %s", selectData.Name())
	}
	if !strings.Contains(source, "gomixListbox(") {
		t.Error("script does not build on the gomixListbox engine")
	}
	for _, binding := range []RegisteredBinding{nativeBinding, triggerBinding, valueTextBinding, clearTriggerBinding, contentBinding} {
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
	for _, want := range []string{"appearance:base-select", "::picker(select)", `[data-mode="custom"]`, ".gomix-select__trigger"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}
