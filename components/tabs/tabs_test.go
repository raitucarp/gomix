package tabs

import (
	"regexp"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func settings() *RootComponent {
	return Root(
		List(
			Trigger("account", element.Text("Account")),
			Trigger("password", element.Text("Password")),
			Trigger("billing", element.Text("Billing")).Disabled(),
		),
		Content("account", element.Text("Your name and email.")),
		Content("password", element.Text("A new password.")),
		Content("billing", element.Text("Your plan.")),
	)
}

func TestRendersTheTabsPattern(t *testing.T) {
	html := settings().Element().Render()
	for _, want := range []string{
		`role="tablist"`, `aria-orientation="horizontal"`, `role="tab"`, `role="tabpanel"`, `type="button"`,
		`aria-controls="gomix-tabs-`, `aria-labelledby="gomix-tabs-`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
	if strings.Count(html, `role="tab"`) != 3 || strings.Count(html, `role="tabpanel"`) != 3 {
		t.Errorf("expected three tabs and three panels:\n%s", html)
	}
}

func TestFirstTabIsSelectedOnTheServer(t *testing.T) {
	tabs := settings()
	account, password := tabs.list.triggers[0].element, tabs.list.triggers[1].element
	if account.GetAttribute("aria-selected") != "true" || account.GetAttribute("tabindex") != "0" {
		t.Errorf("first tab not selected: %s", account.Render())
	}
	if password.GetAttribute("aria-selected") != "false" || password.GetAttribute("tabindex") != "-1" {
		t.Errorf("second tab selected: %s", password.Render())
	}
	if hasAttribute(tabs.contents[0].element, "hidden") || !hasAttribute(tabs.contents[1].element, "hidden") {
		t.Errorf("only the first panel must show:\n%s", tabs.Element().Render())
	}
}

func TestDefaultValueSelectsThatTab(t *testing.T) {
	tabs := settings().DefaultValue("password")
	if tabs.list.triggers[1].element.GetAttribute("aria-selected") != "true" {
		t.Errorf("password tab not selected:\n%s", tabs.Element().Render())
	}
	if !hasAttribute(tabs.contents[0].element, "hidden") || hasAttribute(tabs.contents[1].element, "hidden") {
		t.Errorf("password panel not shown alone:\n%s", tabs.Element().Render())
	}
	if got := tabs.Element().GetAttribute("x-data"); got != `gomixTabs({"value":"password"})` {
		t.Errorf("x-data = %s", got)
	}
}

func TestDisabledTabIsSkipped(t *testing.T) {
	tabs := Root(
		List(Trigger("a", element.Text("A")).Disabled(), Trigger("b", element.Text("B"))),
		Content("a", element.Text("A")), Content("b", element.Text("B")),
	)
	if tabs.options.Value != "b" {
		t.Errorf("selected %q, want the first enabled tab", tabs.options.Value)
	}
	if html := tabs.Element().Render(); !strings.Contains(html, "disabled") {
		t.Errorf("disabled tab is not disabled:\n%s", html)
	}
}

func TestBehaviourAttributes(t *testing.T) {
	html := settings().ManualActivation().Element().Render()
	for _, want := range []string{
		`x-data="gomixTabs({&#34;value&#34;:&#34;account&#34;,&#34;manual&#34;:true})"`,
		`x-modelable="value"`, `x-bind="trigger"`, `x-bind="content"`, "gomixRovingFocus", "data-roving-item",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
}

func TestVerticalTurnsTheArrowKeys(t *testing.T) {
	html := settings().Vertical().Element().Render()
	for _, want := range []string{`data-orientation="vertical"`, `aria-orientation="vertical"`, `&#34;orientation&#34;:&#34;vertical&#34;`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
}

func TestIDRenamesTheLinks(t *testing.T) {
	html := settings().Id("profile").Element().Render()
	for _, want := range []string{`id="profile-trigger-account"`, `aria-controls="profile-content-account"`, `aria-labelledby="profile-trigger-account"`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := settings().Variant(Enclosed).Size(SizeLg).Palette(ui.PaletteBlue).Element().Render()
	short := settings().VariantEnclosed().SizeLarge().PaletteBlue().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-variant="enclosed"`, `data-size="lg"`, `data-palette="blue"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestIndicatorIsHiddenFromAssistiveTechnology(t *testing.T) {
	html := Root(List(Trigger("a", element.Text("A"))).Indicator(), Content("a")).Element().Render()
	if !strings.Contains(html, `gomix-tabs__indicator`) || !strings.Contains(html, `aria-hidden="true"`) {
		t.Errorf("indicator missing or exposed:\n%s", html)
	}
}

func TestScriptDefinesTheBehaviour(t *testing.T) {
	if err := behavior.CheckScript(scripts, tabsData, triggerBinding, contentBinding); err != nil {
		t.Error(err)
	}
	bundle, err := behavior.Script()
	if err != nil || !strings.Contains(bundle, "gomixTabs") {
		t.Errorf("bundle lacks gomixTabs: %v", err)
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
	for _, want := range []string{".gomix-tabs__trigger", `[data-variant="line"]`, `[data-orientation="vertical"]`, `[data-fitted="true"]`, "aria-selected=true"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}

func hasAttribute(element *element.HtmlElement, key string) bool {
	for _, attribute := range element.GetNode().Attr {
		if attribute.Key == key {
			return true
		}
	}
	return false
}

// A scrollable list scrolls sideways without a scrollbar, and its rules
// come after the looks', so its tabs stay off the line in every look.
func TestScrollableListScrollsAfterTheLooks(t *testing.T) {
	html := settings().VariantLine().Scrollable().Element().Render()
	if !strings.Contains(html, `data-scrollable="true"`) {
		t.Errorf("Scrollable sets no attribute:\n%s", html)
	}
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	scrollable := strings.Index(all, `[data-scrollable="true"]`)
	line := strings.Index(all, `[data-variant="line"]`)
	if scrollable < 0 || line < 0 || scrollable < line {
		t.Errorf("the scrollable rules must follow the line look's: scrollable at %d, line at %d", scrollable, line)
	}
	for _, want := range []string{"overflow-x:auto", "scrollbar-width:none"} {
		if !strings.Contains(all[scrollable:], want) {
			t.Errorf("the scrollable rules lack %s", want)
		}
	}
}
