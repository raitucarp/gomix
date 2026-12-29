package command

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func actions() *RootComponent {
	return Root("actions",
		ItemGroup("Pages",
			Item("home", "Home").Href("/"),
			Item("settings", "Settings").Shortcut("Ctrl", ","),
		),
		Separator(),
		ItemGroup("Theme",
			Item("dark", "Use dark theme").Keywords("night", "dim"),
			Item("light", "Use light theme").Disabled(),
		),
	)
}

func TestPaletteFollowsTheComboboxPattern(t *testing.T) {
	html := actions().Placeholder("Type a command").Element().Render()
	for _, want := range []string{
		`type="search"`, `role="combobox"`, `aria-expanded="true"`, `aria-autocomplete="list"`,
		`aria-controls="gomix-command-actions-list"`, `placeholder="Type a command"`, `aria-label="Search commands"`,
		`id="gomix-command-actions-list" role="listbox"`, `data-option-group="" aria-labelledby="gomix-command-actions-group-0"`,
		`id="gomix-command-actions-option-2"`, `role="separator"`, `data-href="/"`, `data-keywords="night dim"`,
		`aria-keyshortcuts="Ctrl+,"`, `<kbd>Ctrl</kbd><kbd>,</kbd>`, `aria-disabled="true"`,
		`x-data="gomixCommand({&#34;loop&#34;:true})"`, `x-bind="root"`, `x-bind="input"`, `x-bind="option"`, `x-bind="empty"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("palette lacks %s:\n%s", want, html)
		}
	}
}

func TestModalPutsThePaletteInADialog(t *testing.T) {
	modal := Modal(actions()).Hotkey("k")
	html := modal.Element().Render()
	for _, want := range []string{
		`<dialog`, `id="gomix-command-actions"`, `closedby="any"`, `aria-keyshortcuts="Control+k Meta+k"`,
		`gomixCommandDialog({&#34;hotkey&#34;:&#34;k&#34;})`, `x-bind="dialog"`, `autofocus=""`, `data-variant="plain"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("modal lacks %s:\n%s", want, html)
		}
	}
	trigger := ModalTrigger(modal, Text("Search")).Element().Render()
	for _, want := range []string{`commandfor="gomix-command-actions"`, `command="show-modal"`, `aria-haspopup="dialog"`, ">Search</button>"} {
		if !strings.Contains(trigger, want) {
			t.Errorf("trigger lacks %s:\n%s", want, trigger)
		}
	}
}

func TestOptionsReachTheBehaviour(t *testing.T) {
	html := actions().NoLoop().Filter(FilterStartsWith).Empty("Nothing found").Element().Render()
	for _, want := range []string{`gomixCommand({&#34;loop&#34;:false,&#34;filter&#34;:&#34;startsWith&#34;})`, "Nothing found"} {
		if !strings.Contains(html, want) {
			t.Errorf("palette lacks %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := actions().Variant(Elevated).Size(SizeLg).Palette(PaletteBlue).Filter(FilterContains).Element().Render()
	short := actions().VariantElevated().SizeLarge().PaletteBlue().FilterContains().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-variant="elevated"`, `data-size="lg"`, `data-palette="blue"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestScriptsDefineTheBehavioursAndTheirBindings(t *testing.T) {
	for file, data := range map[string]RegisteredData{"scripts/gomixCommand.js": commandData, "scripts/gomixCommandDialog.js": dialogData} {
		content, err := fs.ReadFile(scripts, file)
		if err != nil {
			t.Fatal(err)
		}
		source := string(content)
		if !strings.Contains(source, "function "+data.Name()+"(") ||
			!strings.Contains(source, `Alpine.data("`+data.Name()+`", `+data.Name()+`)`) {
			t.Errorf("%s does not define and register %s", file, data.Name())
		}
	}
	content, _ := fs.ReadFile(scripts, "scripts/gomixCommand.js")
	dialog, _ := fs.ReadFile(scripts, "scripts/gomixCommandDialog.js")
	source := string(content) + string(dialog)
	for _, binding := range []RegisteredBinding{rootBinding, inputBinding, optionBinding, emptyBinding, dialogBinding} {
		if !regexp.MustCompile(`(?m)^\s+` + binding.Name() + `: \{`).MatchString(source) {
			t.Errorf("scripts do not define the %s binding", binding.Name())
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
	for _, want := range []string{".gomix-command__item", "[hidden]", `::backdrop`} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}
