package navigationmenu

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func site() *RootComponent {
	return Root(
		Item("products",
			Trigger(element.Text("Products")),
			Content(
				Link("/analytics", element.Text("Analytics")),
				Link("/automation", element.Text("Automation")),
			),
		),
		Item("pricing", Link("/pricing", element.Text("Pricing")).Current()),
	)
}

func TestRendersANavigationLandmarkNotAMenu(t *testing.T) {
	html := site().Element().Render()
	for _, want := range []string{`<nav`, `aria-label="Main"`, `<ul`, `href="/pricing"`, `aria-current="page"`, `aria-expanded="false"`, `type="button"`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
	if strings.Contains(html, `role="menu`) {
		t.Errorf("a site navigation must not use the ARIA menu roles:\n%s", html)
	}
}

func TestPanelsArePopoversOpenedByTheirTrigger(t *testing.T) {
	menu := site()
	trigger, content := menu.items[0].trigger.element, menu.items[0].content.element
	id := content.GetAttribute("id")
	if content.GetAttribute("popover") != "auto" || trigger.GetAttribute("popovertarget") != id || id == "" {
		t.Errorf("panel not a popover of its trigger:\n%s", menu.Element().Render())
	}
	if content.GetNode().Parent != menu.element.GetNode() {
		t.Error("panel must follow the list, not sit inside it")
	}
	if !strings.Contains(content.GetAttribute("x-init"), "$gomixAnchor") {
		t.Errorf("panel not anchored: %s", content.Render())
	}
}

func TestBehaviourAttributes(t *testing.T) {
	html := site().Delays(100*time.Millisecond, 500*time.Millisecond).Element().Render()
	for _, want := range []string{
		`x-data="gomixNavigationMenu({&#34;openDelay&#34;:100,&#34;closeDelay&#34;:500,&#34;hover&#34;:true})"`,
		`x-bind="trigger"`, `x-bind="content"`, "gomixRovingFocus", "data-roving-item",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
	if clicked := site().OpenOnClick().Element().GetAttribute("x-data"); !strings.Contains(clicked, `"hover":false`) {
		t.Errorf("OpenOnClick kept hover: %s", clicked)
	}
}

func TestViewportSharesOnePopover(t *testing.T) {
	menu := site().Viewport()
	html := menu.Element().Render()
	if strings.Count(html, `popover="auto"`) != 1 || !strings.Contains(html, `x-bind="viewport"`) || strings.Contains(html, "popovertarget") {
		t.Errorf("viewport is not the only popover:\n%s", html)
	}
	if menu.items[0].content.element.GetNode().Parent != menu.viewport.GetNode() {
		t.Error("panel not moved into the viewport")
	}
	if !strings.Contains(menu.Element().GetAttribute("x-data"), `"viewport":true`) {
		t.Errorf("viewport not passed on: %s", menu.Element().GetAttribute("x-data"))
	}
}

func TestVerticalOpensPanelsToTheSide(t *testing.T) {
	menu := site().Vertical()
	html := menu.Element().Render()
	if !strings.Contains(html, `data-orientation="vertical"`) || !strings.Contains(html, `&#34;orientation&#34;:&#34;vertical&#34;`) {
		t.Errorf("not vertical:\n%s", html)
	}
	if menu.items[0].content.element.GetAttribute("data-placement") != "right-start" {
		t.Errorf("panel not placed to the side: %s", menu.items[0].content.element.Render())
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := site().Variant(Solid).Size(SizeLg).Palette(ui.PaletteBlue).Element().Render()
	short := site().VariantSolid().SizeLarge().PaletteBlue().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-variant="solid"`, `data-size="lg"`, `data-palette="blue"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestScriptDefinesTheBehaviour(t *testing.T) {
	if err := behavior.CheckScript(scripts, menuData, triggerBinding, contentBinding, viewportBinding); err != nil {
		t.Error(err)
	}
	bundle, err := behavior.Script()
	if err != nil || !strings.Contains(bundle, "gomixNavigationMenu") {
		t.Errorf("bundle lacks gomixNavigationMenu: %v", err)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	for _, rule := range recipe.CSS(theme.Default) {
		if regexp.MustCompile(`[:;{]\s*;|:\s*}`).MatchString(rule) || strings.Contains(rule, "pxpx") {
			t.Errorf("empty or broken declaration in %q", rule)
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
	for _, want := range []string{".gomix-navigation-menu__content", "inset:auto", "aria-expanded=true", `[data-variant="solid"]`} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}

func TestIDRenamesThePanels(t *testing.T) {
	html := site().ID("header").Element().Render()
	if !strings.Contains(html, `popovertarget="header-products"`) || !strings.Contains(html, `id="header-products"`) {
		t.Errorf("ID not applied:\n%s", html)
	}
	viewport := site().Viewport().ID("footer").Element().Render()
	if !strings.Contains(viewport, `id="footer-viewport"`) || !strings.Contains(viewport, `aria-controls="footer-products"`) {
		t.Errorf("ID not applied in a viewport:\n%s", viewport)
	}
}

// A trigger marked current says so with aria-current, which the recipe
// styles, so the bar shows the reader's place while its panel is shut.
func TestCurrentMarksTheTrigger(t *testing.T) {
	rendered := Root(Item("docs", Trigger(element.Text("Docs")).Current(), Content(Link("/guide", element.Text("Guide"))))).Element().Render()
	if !strings.Contains(rendered, `aria-current="true"`) {
		t.Errorf("a current trigger renders %s", rendered)
	}
	if all := strings.Join(recipe.CSS(theme.Default), "\n"); !strings.Contains(all, "trigger") || !strings.Contains(all, "aria-current") {
		t.Error("the recipe does not style a current trigger")
	}
}
