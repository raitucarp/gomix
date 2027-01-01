package segmented_control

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

func views() *RootComponent {
	return Root(
		Item("list", element.Text("List")),
		Item("board", element.Text("Board")),
		Item("calendar", element.Text("Calendar")),
	)
}

func TestItemsAreRadiosOfOneGroup(t *testing.T) {
	markup := render(views().Name("view").DefaultValue("board").Label("View"))
	if strings.Count(markup, `type="radio"`) != 3 || strings.Count(markup, `name="view"`) != 3 {
		t.Errorf("items are not radios named view:\n%s", markup)
	}
	for _, want := range []string{`role="radiogroup"`, `aria-label="View"`, `aria-orientation="horizontal"`, `value="board" class="gomix-segmented-control__input" data-scope="segmented-control" data-part="input" name="view" checked`, `x-data="gomixSegmentedControl(null)"`, `x-bind="indicator"`} {
		if !strings.Contains(markup, want) {
			t.Errorf("segmented control lacks %s:\n%s", want, markup)
		}
	}
	if strings.Count(markup, "checked") != 1 {
		t.Errorf("want one checked item:\n%s", markup)
	}
}

func TestUnnamedControlGroupsItsItems(t *testing.T) {
	markup := render(views())
	if strings.Count(markup, `name="gomix-segmented-control-`) != 3 || render(views()) != markup {
		t.Errorf("unnamed items lack a stable shared name:\n%s", markup)
	}
}

func TestIndicatorIsHiddenUntilPlaced(t *testing.T) {
	markup := render(views())
	if !strings.Contains(markup, `data-part="indicator" hidden="" aria-hidden="true"`) {
		t.Errorf("indicator not hidden on the server:\n%s", markup)
	}
}

func TestDisabledItemsCannotBeChosen(t *testing.T) {
	markup := render(Root(Item("a", element.Text("A")), Item("b", element.Text("B")).Disabled()))
	if strings.Count(markup, " disabled") != 1 || strings.Count(markup, "data-disabled") != 1 {
		t.Errorf("want one disabled item:\n%s", markup)
	}
	if all := render(views().Disabled()); strings.Count(all, " disabled") != 3 {
		t.Errorf("disabled control has enabled items:\n%s", all)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := render(views().Orientation(ui.OrientationVertical).Size(SizeSm))
	short := render(views().OrientationVertical().SizeSmall())
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-orientation="vertical"`, `aria-orientation="vertical"`, `data-size="sm"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestScriptDefinesEveryBinding(t *testing.T) {
	if err := behavior.CheckScript(scripts, segmentedControlData, indicatorBinding); err != nil {
		t.Fatal(err)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	rules := recipe.CSS(theme.Default)
	assertValidCSS(t, rules)
	all := strings.Join(rules, "\n")
	for _, want := range []string{":not([data-animated]) > :has(:checked)", ".gomix-segmented-control__indicator:is([hidden])", "flex-direction:column"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
	if strings.Contains(all, "overflow:overflow") {
		t.Error("the visually hidden radio keeps an invalid overflow value")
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
