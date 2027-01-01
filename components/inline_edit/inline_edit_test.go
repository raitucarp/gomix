package inline_edit

import (
	"html"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestFieldHoldsTheValueAndShowsWithoutScript(t *testing.T) {
	markup := render(Root(Preview(), Input()).DefaultValue("Weekly report").Name("title").Label("Report title"))
	for _, want := range []string{`<input type="text" class="gomix-inline-edit__input"`, `value="Weekly report"`, `name="title"`, `aria-label="Report title"`, `x-bind="field"`, `x-bind="preview"`, `x-data="gomixInlineEdit({"activation":"focus","submit":"both"})"`} {
		if !strings.Contains(markup, want) {
			t.Errorf("inline edit lacks %s:\n%s", want, markup)
		}
	}
	if strings.Contains(markup, `data-part="input" hidden`) || !strings.Contains(markup, `data-part="preview" hidden`) {
		t.Errorf("the field must show and the preview hide before the script runs:\n%s", markup)
	}
}

func TestMissingPartsAreAdded(t *testing.T) {
	markup := render(Root().DefaultValue("Draft"))
	if !strings.Contains(markup, `data-part="preview"`) || !strings.Contains(markup, `data-part="input"`) {
		t.Errorf("default parts missing:\n%s", markup)
	}
}

func TestTextareaHoldsTheValueAsText(t *testing.T) {
	markup := render(Root(Preview(), Textarea()).DefaultValue("Line one").DefaultValue("Two lines"))
	if !strings.Contains(markup, `rows="3"`) || !strings.Contains(markup, ">Two lines</textarea>") || strings.Contains(markup, "Line one</textarea>") {
		t.Errorf("textarea value wrong:\n%s", markup)
	}
}

func TestTriggersAreLabelledButtonsHiddenUntilScripted(t *testing.T) {
	markup := render(Root(Preview(), Input(), Control(EditTrigger(), SubmitTrigger(), CancelTrigger(element.Text("Discard")))))
	for _, want := range []string{`aria-label="Edit"`, `data-glyph="pencil"`, `aria-label="Save"`, `data-glyph="check"`, ">Discard</button>", `x-bind="editTrigger"`, `x-bind="submitTrigger"`, `x-bind="cancelTrigger"`} {
		if !strings.Contains(markup, want) {
			t.Errorf("triggers lack %s:\n%s", want, markup)
		}
	}
	if strings.Count(markup, `type="button"`) != 3 || strings.Count(markup, `hidden=""`) != 4 {
		t.Errorf("want three buttons and the preview hidden:\n%s", markup)
	}
}

func TestDisabledDisablesFieldAndTriggers(t *testing.T) {
	markup := render(Root(Preview(), Input(), Control(EditTrigger(), SubmitTrigger())).Disabled())
	if strings.Count(markup, " disabled") != 3 {
		t.Errorf("field and triggers not all disabled:\n%s", markup)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := render(Root().Activation(ActivationDoubleClick).Submit(SubmitEnter).Size(SizeLg).Palette(ui.PalettePurple))
	short := render(Root().ActivationDoubleClick().SubmitEnter().SizeLarge().PalettePurple())
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`"activation":"dblclick"`, `"submit":"enter"`, `data-size="lg"`, `data-palette="purple"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestScriptDefinesEveryBinding(t *testing.T) {
	if err := behavior.CheckScript(scripts, inlineEditData, previewBinding, fieldBinding, editTriggerBinding, submitTriggerBinding, cancelTriggerBinding); err != nil {
		t.Fatal(err)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	rules := recipe.CSS(theme.Default)
	assertValidCSS(t, rules)
	all := strings.Join(rules, "\n")
	for _, want := range []string{"field-sizing:content", ".gomix-inline-edit__input:is([hidden])", ".gomix-inline-edit__preview[data-placeholder-shown]"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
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
