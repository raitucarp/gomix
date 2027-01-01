package tags_input

import (
	"html"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestTagsSubmitUnderTheName(t *testing.T) {
	markup := render(Root().Name("topics").DefaultValue("go", "web").Placeholder("Add a topic").Label("Topics"))
	for _, want := range []string{
		`data-part="item" data-value="go"`,
		`type="hidden" value="go" class="gomix-tags-input__item-value" data-scope="tags-input" data-part="item-value" name="topics"`,
		`type="hidden" value="web"`,
		`aria-label="Remove web"`,
		`placeholder="Add a topic"`, `aria-label="Topics"`,
		`x-data="gomixTagsInput({"delimiter":","})"`, `x-bind="control"`, `x-bind="input"`, `x-bind="deleteTrigger"`,
		`aria-live="polite"`,
	} {
		if !strings.Contains(markup, want) {
			t.Errorf("tags input lacks %s:\n%s", want, markup)
		}
	}
	if strings.Count(markup, `name="topics"`) != 3 {
		t.Errorf("want two tags and the text box named topics:\n%s", markup)
	}
}

func TestTemplateHoldsAnUnnamedTag(t *testing.T) {
	markup := render(Root().Name("topics"))
	start := strings.Index(markup, "<template")
	end := strings.Index(markup, "</template>")
	if start < 0 || end < start {
		t.Fatalf("no item template:\n%s", markup)
	}
	template := markup[start:end]
	if strings.Contains(template, "name=") || !strings.Contains(template, `data-part="item-delete-trigger"`) || !strings.Contains(template, `aria-label="Remove"`) {
		t.Errorf("template tag wrong:\n%s", template)
	}
}

func TestRemoveButtonsWaitForTheScript(t *testing.T) {
	markup := render(Root().DefaultValue("a", "b"))
	if strings.Count(markup, `tabindex="-1" aria-label="Remove`) != 3 || strings.Count(markup, `hidden=""`) != 3 {
		t.Errorf("remove buttons not hidden and out of the tab order:\n%s", markup)
	}
}

func TestOptionsReachTheScript(t *testing.T) {
	markup := render(Root().Delimiter(";").Maximum(3).Pattern(`[a-z]+`).AllowDuplicates())
	if !strings.Contains(markup, `gomixTagsInput({"delimiter":";","max":3,"pattern":"[a-z]+","allowDuplicates":true})`) || !strings.Contains(markup, `data-max="3"`) {
		t.Errorf("options missing:\n%s", markup)
	}
}

func TestDisabledTagsSubmitNothing(t *testing.T) {
	markup := render(Root().Name("topics").Disabled().DefaultValue("a", "b"))
	if strings.Count(markup, " disabled") != 5 {
		t.Errorf("want the text box and every tag input and button disabled:\n%s", markup)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := render(Root().Variant(Subtle).Size(SizeLg).Palette(ui.PaletteTeal))
	short := render(Root().VariantSubtle().SizeLarge().PaletteTeal())
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-variant="subtle"`, `data-size="lg"`, `data-palette="teal"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestScriptDefinesEveryBinding(t *testing.T) {
	var messages []behavior.ScriptMessage
	for _, said := range tagsInputMessages {
		messages = append(messages, said.message)
	}
	if err := behavior.CheckMessages(scripts, tagsInputData, messages...); err != nil {
		t.Error(err)
	}
	if err := behavior.CheckScript(scripts, tagsInputData, controlBinding, inputBinding, deleteTriggerBinding); err != nil {
		t.Fatal(err)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	rules := recipe.CSS(theme.Default)
	assertValidCSS(t, rules)
	all := strings.Join(rules, "\n")
	for _, want := range []string{`.gomix-tags-input__control[data-variant="outline"]):is(.gomix-tags-input[data-invalid] > :focus-within)`, ".gomix-tags-input__item[data-highlighted]", ".gomix-tags-input__item-delete-trigger:is([hidden])"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
	if strings.Contains(all, "overflow:overflow") {
		t.Error("the live region keeps an invalid overflow value")
	}
}

// render renders a component with its attributes unescaped, so JSON options
// read as written.
func render(component components.IsComponent) string {
	return html.UnescapeString(component.Element().Render())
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
