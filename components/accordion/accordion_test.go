package accordion

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func faq() *RootComponent {
	return Root(
		Item("shipping", Trigger(element.Text("Shipping")), Content(element.Text("Two working days."))),
		Item("returns", Trigger(element.Text("Returns")), Content(element.Text("Within 30 days."))),
	)
}

func TestItemsShareOneNameSoOneStaysOpen(t *testing.T) {
	html := faq().Element().Render()
	name := "gomix-accordion-"
	if strings.Count(html, `name="`+name) != 2 {
		t.Fatalf("items do not share a group name:\n%s", html)
	}
	if faq().Element().Render() != html {
		t.Error("the group name changes between renders")
	}
}

func TestMultipleLetsItemsOpenIndependently(t *testing.T) {
	if html := faq().Multiple().Element().Render(); strings.Contains(html, `name="`) {
		t.Errorf("multiple accordion still groups its items:\n%s", html)
	}
}

func TestDefaultValueOpensOnlyThatItem(t *testing.T) {
	html := faq().DefaultValue("returns").Element().Render()
	if strings.Count(html, " open") != 1 || !strings.Contains(html, `data-value="returns" open`) && !strings.Contains(html, `open=""`) {
		t.Errorf("expected only the returns item open:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := faq().Variant(Enclosed).Size(SizeLg).Palette(ui.PaletteBlue).Element().Render()
	short := faq().VariantEnclosed().SizeLarge().PaletteBlue().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-variant="enclosed"`, `data-size="lg"`, `data-palette="blue"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestTriggersJoinTheRovingFocusGroup(t *testing.T) {
	html := faq().Element().Render()
	if !strings.Contains(html, "gomixRovingFocus") || strings.Count(html, "data-roving-item") != 2 {
		t.Errorf("triggers are not roving items:\n%s", html)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	for _, rule := range recipe.CSS(theme.Default) {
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
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, want := range []string{".gomix-accordion__trigger", `[data-variant="enclosed"]`, "scale:"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}

func TestDisabledItemCannotBeToggled(t *testing.T) {
	html := Root(
		Item("gift", Trigger(element.Text("Gift")), Content(element.Text("Unavailable."))).Disabled(),
	).Element().Render()
	for _, want := range []string{"data-disabled", `aria-disabled="true"`, `tabindex="-1"`} {
		if !strings.Contains(html, want) {
			t.Errorf("disabled item lacks %s:\n%s", want, html)
		}
	}
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	if !strings.Contains(all, "pointer-events:none") {
		t.Errorf("disabled trigger still takes the pointer:\n%s", all)
	}
}

func TestIDNamesTheGroupAndLinksTriggersToContent(t *testing.T) {
	html := faq().Id("faq").Element().Render()
	for _, want := range []string{
		`id="faq"`,
		`name="faq"`,
		`id="faq-trigger-shipping" aria-controls="faq-content-shipping"`,
		`id="faq-content-shipping" aria-labelledby="faq-trigger-shipping"`,
		`id="faq-trigger-returns" aria-controls="faq-content-returns"`,
		`id="faq-content-returns" aria-labelledby="faq-trigger-returns"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
	if strings.Count(html, `name="faq"`) != 2 || strings.Contains(html, `name="gomix-accordion-`) {
		t.Errorf("items are not grouped by the id alone:\n%s", html)
	}
}

func TestAccordionsWithTheSameValuesStaySeparateWithIDs(t *testing.T) {
	first, second := faq().Id("first").Element().Render(), faq().Id("second").Element().Render()
	if strings.Contains(second, `name="first"`) || !strings.Contains(second, `name="second"`) || !strings.Contains(first, `name="first"`) {
		t.Errorf("accordions share a group:\n%s\n%s", first, second)
	}
}

func TestDefaultIDsLinkTriggersToContent(t *testing.T) {
	html := faq().Element().Render()
	base := baseID(faq().items)
	for _, want := range []string{
		`id="` + base + `-trigger-shipping" aria-controls="` + base + `-content-shipping"`,
		`id="` + base + `-content-shipping" aria-labelledby="` + base + `-trigger-shipping"`,
		`role="region"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
}

func TestIDKeepsAMultipleAccordionUngrouped(t *testing.T) {
	for _, accordion := range []*RootComponent{faq().Multiple().Id("faq"), faq().Id("faq").Multiple()} {
		html := accordion.Element().Render()
		if strings.Contains(html, `name="`) || !strings.Contains(html, `aria-controls="faq-content-shipping"`) {
			t.Errorf("multiple accordion with an id is grouped or unlinked:\n%s", html)
		}
	}
}
