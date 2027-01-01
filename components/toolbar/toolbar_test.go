package toolbar

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func formatting() *RootComponent {
	return Root(
		Button(element.Text("Bold")).Pressed(),
		Button(element.Text("Italic")),
		Separator(),
		Group(Button(element.Text("Left")), Button(element.Text("Right")).Disabled()).Label("Alignment"),
		Link("/help", element.Text("Help")),
	).Label("Formatting")
}

func TestToolbarIsOneFocusGroup(t *testing.T) {
	html := formatting().Element().Render()
	for _, want := range []string{
		`role="toolbar"`, `aria-label="Formatting"`, "gomixRovingFocus", `&#34;orientation&#34;:&#34;horizontal&#34;`,
		`&#34;loop&#34;:false`, `&#34;typeahead&#34;:false`, `role="group"`, `aria-label="Alignment"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("toolbar lacks %s:\n%s", want, html)
		}
	}
	if count := strings.Count(html, "data-roving-item"); count != 5 {
		t.Errorf("expected 5 roving items, got %d:\n%s", count, html)
	}
}

func TestButtonsAreButtons(t *testing.T) {
	html := formatting().Element().Render()
	for _, want := range []string{`<button type="button" class="gomix-toolbar__button"`, `aria-pressed="true"`, " disabled", `<a href="/help" class="gomix-toolbar__link"`} {
		if !strings.Contains(html, want) {
			t.Errorf("toolbar lacks %s:\n%s", want, html)
		}
	}
}

func TestSeparatorsRunAcrossTheToolbar(t *testing.T) {
	horizontal := formatting().Element().Render()
	if !strings.Contains(horizontal, `role="separator" aria-orientation="vertical"`) {
		t.Errorf("a horizontal toolbar has vertical separators:\n%s", horizontal)
	}
	vertical := formatting().OrientationVertical().Element().Render()
	for _, want := range []string{`role="separator" aria-orientation="horizontal"`, `aria-orientation="vertical"`, `&#34;orientation&#34;:&#34;vertical&#34;`} {
		if !strings.Contains(vertical, want) {
			t.Errorf("vertical toolbar lacks %s:\n%s", want, vertical)
		}
	}
}

func TestItemKeepsTheControlsOwnParts(t *testing.T) {
	control := element.Select().Element()
	control.AddAttribute("data-part", "root")
	html := Root(Item(control)).Element().Render()
	for _, want := range []string{`data-part="root"`, "gomix-toolbar__item", "data-roving-item"} {
		if !strings.Contains(html, want) {
			t.Errorf("item lacks %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := formatting().Variant(Subtle).Size(SizeLg).Orientation(ui.OrientationVertical).Palette(ui.PaletteBlue).Element().Render()
	short := formatting().VariantSubtle().SizeLarge().OrientationVertical().PaletteBlue().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-variant="subtle"`, `data-size="lg"`, `data-palette="blue"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s in %s", attribute, short)
		}
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, rule := range recipe.CSS(theme.Default) {
		assertValidCSS(t, rule)
	}
	for _, want := range []string{".gomix-toolbar__button", ".gomix-toolbar__link", "aria-pressed", ":disabled", "cursor:not-allowed"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}

func assertValidCSS(t *testing.T, rule string) {
	t.Helper()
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
			return
		}
	}
}

func TestStyledItemKeepsItsUtilityClass(t *testing.T) {
	control := element.Select().Element().Style(styles.Px(3))
	utility := control.GetData("classname")
	toolbar := Root(Item(control))
	components.ExtractCSS(toolbar.Component())
	html := toolbar.Element().Render()
	if !strings.Contains(html, "gomix-toolbar__item "+utility) {
		t.Errorf("item lost its utility class %s:\n%s", utility, html)
	}
}
