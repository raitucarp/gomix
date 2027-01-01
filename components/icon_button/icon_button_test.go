package icon_button

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestIconButtonIsALabelledSquareButton(t *testing.T) {
	html := Root("Search", ui.RenderGlyph(ui.GlyphSearch)).Element().Render()
	for _, want := range []string{"<button", `aria-label="Search"`, "data-icon-only", `data-glyph="search"`, `class="gomix-button"`} {
		if !strings.Contains(html, want) {
			t.Errorf("icon button lacks %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root("Menu", ui.RenderGlyph(ui.GlyphMenu)).Variant(Ghost).Size(SizeXs).Palette(ui.PaletteRed).CommandFor("menu").Command(CommandTogglePopover).Element().Render()
	short := Root("Menu", ui.RenderGlyph(ui.GlyphMenu)).VariantGhost().SizeExtraSmall().PaletteRed().CommandFor("menu").CommandTogglePopover().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, want := range []string{`data-variant="ghost"`, `data-size="xs"`, `data-palette="red"`, `command="toggle-popover"`} {
		if !strings.Contains(short, want) {
			t.Errorf("missing %s:\n%s", want, short)
		}
	}
}

func TestStatesReachTheButton(t *testing.T) {
	html := Root("Save", ui.RenderGlyph(ui.GlyphCheck)).Label("Save draft").Loading().Element().Render()
	for _, want := range []string{`aria-label="Save draft"`, `aria-busy="true"`, "disabled", "gomix-spinner"} {
		if !strings.Contains(html, want) {
			t.Errorf("icon button lacks %s:\n%s", want, html)
		}
	}
	if link := Root("Home", ui.RenderGlyph(ui.GlyphMenu)).AsLink("/").Element().Render(); !strings.Contains(link, `href="/"`) {
		t.Errorf("link form lacks its address:\n%s", link)
	}
}

func TestPageCSSIsValid(t *testing.T) {
	page := Root("Search", ui.RenderGlyph(ui.GlyphSearch)).Element()
	all := checkCSS(t, []string{components.PageStyles(theme.Default, page.GetNode())})
	if !strings.Contains(all, "gomix-button") {
		t.Errorf("page CSS lacks the button recipe:\n%s", all)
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
