package combobox

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func countries() *RootComponent {
	return Root("country",
		Item("fr", "France"),
		Item("de", "Germany"),
		ItemGroup("Asia",
			Item("id", "Indonesia").Keywords("Nusantara"),
			Item("jp", "Japan").Disabled(),
		),
	)
}

func TestInputFollowsTheComboboxPattern(t *testing.T) {
	html := countries().Label("Country").Placeholder("Search").Element().Render()
	for _, want := range []string{
		`role="combobox"`, `aria-autocomplete="list"`, `aria-expanded="false"`,
		`aria-controls="gomix-combobox-country-list"`, `autocomplete="off"`, `placeholder="Search"`,
		`id="gomix-combobox-country-list" role="listbox" aria-labelledby="gomix-combobox-country-label"`,
		`<label for="gomix-combobox-country"`, `popover="manual"`, `data-keywords="Nusantara"`,
		`x-bind="input"`, `x-bind="trigger"`, `x-bind="clearTrigger"`, `x-bind="empty"`, `x-bind="hiddenInputs"`,
		`role="status"`, "No results found",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("combobox lacks %s:\n%s", want, html)
		}
	}
}

func TestDefaultValueFillsTheInputAndTheHiddenInput(t *testing.T) {
	html := countries().DefaultValue("de").Element().Render()
	for _, want := range []string{
		`value="Germany"`, `<input type="hidden" name="country" value="de"/>`,
		`data-value="de" data-label="Germany" aria-selected="true"`, `gomixCombobox({&#34;value&#34;:&#34;de&#34;})`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("combobox lacks %s:\n%s", want, html)
		}
	}
}

func TestCreatableAddsACreateOption(t *testing.T) {
	html := countries().Creatable("Add country").Element().Render()
	for _, want := range []string{`data-create=""`, `x-bind="create"`, `x-bind="createText"`, "Add country “", `&#34;creatable&#34;:true`} {
		if !strings.Contains(html, want) {
			t.Errorf("creatable combobox lacks %s:\n%s", want, html)
		}
	}
}

func TestRemoteOnlySetsHtmxAttributes(t *testing.T) {
	html := countries().Remote(RemoteOptions{Address: "/countries", Delay: 200 * time.Millisecond}).Element().Render()
	for _, want := range []string{
		`name="q"`, `hx-get="/countries"`, `hx-trigger="input changed delay:200ms"`,
		`hx-target="#gomix-combobox-country-items"`, `hx-swap="innerHTML"`, `&#34;remote&#34;:true`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("remote combobox lacks %s:\n%s", want, html)
		}
	}
	defaults := countries().Remote(RemoteOptions{Address: "/countries"}).Element().Render()
	if !strings.Contains(defaults, `hx-trigger="input changed delay:300ms"`) {
		t.Errorf("remote combobox lacks the default delay:\n%s", defaults)
	}
}

func TestDisabledComboboxSubmitsNothing(t *testing.T) {
	html := countries().DefaultValue("fr").Disabled().Element().Render()
	if !strings.Contains(html, `disabled=""`) || strings.Contains(html, `type="hidden"`) {
		t.Errorf("disabled combobox still submits:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := countries().Variant(Flushed).Size(SizeSm).Palette(PalettePurple).Filter(FilterStartsWith).Element().Render()
	short := countries().VariantFlushed().SizeSmall().PalettePurple().FilterStartsWith().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-variant="flushed"`, `data-size="sm"`, `data-palette="purple"`, `&#34;filter&#34;:&#34;startsWith&#34;`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestScriptDefinesTheBehaviourAndItsBindings(t *testing.T) {
	content, err := fs.ReadFile(scripts, "scripts/gomixCombobox.js")
	if err != nil {
		t.Fatal(err)
	}
	source := string(content)
	if !strings.Contains(source, "function "+comboboxData.Name()+"(") ||
		!strings.Contains(source, `Alpine.data("`+comboboxData.Name()+`", `+comboboxData.Name()+`)`) {
		t.Errorf("script does not define and register %s", comboboxData.Name())
	}
	for _, binding := range []RegisteredBinding{inputBinding, triggerBinding, clearTriggerBinding, contentBinding, emptyBinding, createBinding, createTextBinding} {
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
	for _, want := range []string{".gomix-combobox__input", "[hidden]", `[data-variant="flushed"]`} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}
