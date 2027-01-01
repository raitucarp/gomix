package button

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestButtonIsANativeButtonOfTypeButton(t *testing.T) {
	html := Root(element.Text("Save")).Element().Render()
	for _, want := range []string{"<button", `type="button"`, `class="gomix-button"`, `data-variant="solid"`, `data-size="md"`, ">Save</button>"} {
		if !strings.Contains(html, want) {
			t.Errorf("button lacks %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root(element.Text("Save")).Variant(Outline).Size(Size2xl).Palette(ui.PaletteBlue).Type(TypeSubmit).
		SpinnerPlacement(SpinnerPlacementEnd).CommandFor("dialog").Command(CommandShowModal).Element().Render()
	short := Root(element.Text("Save")).VariantOutline().SizeExtraExtraLarge().PaletteBlue().TypeSubmit().
		SpinnerPlacementEnd().CommandFor("dialog").CommandShowModal().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, want := range []string{`data-variant="outline"`, `data-size="2xl"`, `data-palette="blue"`, `type="submit"`, `commandfor="dialog"`, `command="show-modal"`} {
		if !strings.Contains(short, want) {
			t.Errorf("missing %s:\n%s", want, short)
		}
	}
}

func TestIconsAreDecorationAroundTheLabel(t *testing.T) {
	html := Root(element.Text("Next")).StartIcon(ui.RenderGlyph(ui.GlyphChevronLeft)).EndIcon(ui.RenderGlyph(ui.GlyphChevronRight)).Element().Render()
	left, label, right := strings.Index(html, "chevron-left"), strings.Index(html, "Next"), strings.Index(html, "chevron-right")
	if left < 0 || !(left < label && label < right) {
		t.Errorf("icons are not around the label:\n%s", html)
	}
	if strings.Count(html, "gomix-button__icon") != 2 || strings.Count(html, `aria-hidden="true"`) != 2 {
		t.Errorf("icons are not marked as decorative parts:\n%s", html)
	}
}

func TestLoadingCoversTheLabelAndDisablesTheButton(t *testing.T) {
	html := Root(element.Text("Save")).Loading().Element().Render()
	for _, want := range []string{"data-loading", `aria-busy="true"`, "disabled", "gomix-button__content", "gomix-button__overlay", "gomix-spinner", ">Save<"} {
		if !strings.Contains(html, want) {
			t.Errorf("loading button lacks %s:\n%s", want, html)
		}
	}
	if strings.Contains(html, `role="status"`) {
		t.Errorf("the spinner of a busy button is announced on its own:\n%s", html)
	}
}

func TestLoadingTextReplacesTheLabel(t *testing.T) {
	html := Root(element.Text("Save")).Loading().LoadingText("Saving…").SpinnerPlacementEnd().Element().Render()
	if strings.Contains(html, ">Save<") || strings.Index(html, "Saving…") > strings.Index(html, "gomix-spinner") {
		t.Errorf("loading text does not replace the label, spinner last:\n%s", html)
	}
}

func TestOptionsInAnyOrderRenderOnce(t *testing.T) {
	html := Root(element.Text("Go")).StartIcon(ui.RenderGlyph(ui.GlyphCheck)).Loading().Disabled().Element().Render()
	if strings.Count(html, "Go") != 1 || strings.Count(html, "data-glyph") != 1 {
		t.Errorf("re-rendering duplicated children:\n%s", html)
	}
}

func TestLinkFormAndDisabledLink(t *testing.T) {
	html := Root(element.Text("Docs")).AsLink("/docs").Element().Render()
	if !strings.HasPrefix(html, "<a") || !strings.Contains(html, `href="/docs"`) || strings.Contains(html, "type=") {
		t.Errorf("link form is not a link:\n%s", html)
	}
	disabled := Root(element.Text("Docs")).AsLink("/docs").Disabled().Element().Render()
	if strings.Contains(disabled, "href") || !strings.Contains(disabled, `aria-disabled="true"`) {
		t.Errorf("disabled link still navigates:\n%s", disabled)
	}
}

func TestCustomCommandIsDashed(t *testing.T) {
	if CustomCommand("refresh") != "--refresh" {
		t.Errorf("custom command is %q", CustomCommand("refresh"))
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	all := checkCSS(t, recipe.CSS(theme.Default))
	for _, want := range []string{"[data-icon-only][data-size]", "aspect-ratio", `[data-variant="surface"]`, "cursor:not-allowed"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}

// checkCSS fails on any rule that does not parse or holds an empty
// declaration, and returns the rules joined.
func checkCSS(t *testing.T, rules []string) string {
	t.Helper()
	for _, rule := range rules {
		if strings.Contains(rule, "pxpx") || strings.Contains(rule, "%!") || strings.Contains(rule, "infinity+") || strings.Contains(rule, "no-wrap") {
			t.Errorf("malformed value in %q", rule)
		}
		lexer := css.NewParser(parse.NewInputString(rule), false)
		for {
			grammar, _, data := lexer.Next()
			if grammar == css.ErrorGrammar {
				if err := lexer.Err(); err != nil && err.Error() != "EOF" {
					t.Errorf("invalid CSS %q: %v", rule, err)
				}
				break
			}
			if grammar == css.DeclarationGrammar && len(lexer.Values()) == 0 {
				t.Errorf("empty declaration %s in %q", data, rule)
			}
		}
	}
	return strings.Join(rules, "\n")
}
