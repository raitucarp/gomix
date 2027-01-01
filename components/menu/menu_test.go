package menu

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

var expectedCSS = []string{".gomix-menu__item", `[data-variant="solid"]`, "[aria-checked=true]"}

func file() *RootComponent {
	return Root("file",
		Trigger(element.Text("File")),
		Content(
			Item("new", element.Text("New file"), ItemCommand("Ctrl N")),
			Item("help", element.Text("Help")).Href("/help"),
			Item("delete", element.Text("Delete")).Danger().Disabled(),
			Separator(),
			ItemGroup(ItemGroupLabel(element.Text("View")), CheckboxItem("wrap", element.Text("Wrap lines")).Checked()),
			RadioItemGroup(RadioItem("light", element.Text("Light")), RadioItem("dark", element.Text("Dark"))).Value("dark").Label("Theme"),
			Submenu("file-share", TriggerItem(element.Text("Share")), Content(Item("email", element.Text("Email")))),
		),
	)
}

func TestTriggerOpensAMenuPopover(t *testing.T) {
	html := file().Element().Render()
	for _, want := range []string{
		`x-data="gomixMenu"`,
		`popovertarget="file"`, `aria-haspopup="menu"`, `aria-expanded="false"`, `aria-controls="file"`,
		`id="file"`, `role="menu"`, `aria-labelledby="file-trigger"`, `data-placement="bottom-start"`,
		"gomixRovingFocus", `role="menuitem"`, `data-roving-item`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in\n%s", want, html)
		}
	}
}

func TestItemKinds(t *testing.T) {
	html := file().Element().Render()
	for _, want := range []string{
		`<kbd`, `href="/help"`, `data-danger`, `disabled`, `aria-disabled="true"`,
		`role="menuitemcheckbox"`, `aria-checked="true"`, `role="menuitemradio"`,
		`data-value="dark" tabindex="-1" data-roving-item="" aria-checked="true"`,
		`role="separator"`,
		`aria-labelledby="file-group-0"`, `id="file-group-0"`,
		`aria-label="Theme"`,
	} {
		if !strings.Contains(html, want) && !(want == `role="separator"` && strings.Contains(html, "<hr")) {
			t.Errorf("missing %s in\n%s", want, html)
		}
	}
	if strings.Contains(html, `<a type=`) {
		t.Error("link item keeps the button type")
	}
}

func TestSubmenuOpensBesideItsItem(t *testing.T) {
	html := file().Element().Render()
	for _, want := range []string{`popovertarget="file-share"`, `id="file-share"`, `id="file-share-trigger"`, `data-placement="right-start"`, `aria-labelledby="file-share-trigger"`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in\n%s", want, html)
		}
	}
	if strings.Count(html, `role="menu"`) != 2 || strings.Count(html, "gomixRovingFocus") != 2 {
		t.Errorf("each list must be its own focus group:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := file().Variant(Solid).Size(SizeSm).Placement(ui.PlacementTop).Palette(ui.PaletteTeal).Element().Render()
	short := file().VariantSolid().SizeSmall().PlacementTop().PaletteTeal().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-variant="solid"`, `data-size="sm"`, `data-palette="teal"`, `data-placement="top"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestScriptDefinesAndRegistersTheBehaviour(t *testing.T) {
	content, err := fs.ReadFile(scripts, "scripts/"+menuData+".js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), "function "+menuData+"(") || !strings.Contains(string(content), `Alpine.data("`+menuData+`", `+menuData+`)`) {
		t.Errorf("%s.js does not define and register %s", menuData, menuData)
	}
	bundle, err := behavior.Script()
	if err != nil || !strings.Contains(bundle, menuData) {
		t.Errorf("bundle lacks the menu behaviour: %v", err)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	empty := regexp.MustCompile(`[{;][a-z-]+:\s*[;}]`)
	for _, rule := range recipe.CSS(theme.Default) {
		if empty.MatchString(rule) {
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
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, want := range expectedCSS {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}

// A link item can name the language of the page it links to.
func TestLinkItemNamesItsLanguage(t *testing.T) {
	html := Item("indonesian", element.Text("Bahasa Indonesia")).Href("/id/").HrefLang(i18n.Indonesian).Element().Render()
	if !strings.Contains(html, `href="/id/"`) || !strings.Contains(html, `hreflang="id"`) {
		t.Errorf("the link does not name its language: %s", html)
	}
}
