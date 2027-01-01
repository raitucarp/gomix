package group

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

func views() *RootComponent {
	return Root(element.Button(element.Text("Day")), element.Button(element.Text("Week")), element.Button(element.Text("Month")))
}

func TestGroupIsARoleGroupAndMarksItsChildren(t *testing.T) {
	html := views().Label("Calendar view").Element().Render()
	for _, want := range []string{`role="group"`, `aria-label="Calendar view"`, `class="gomix-group__item"`} {
		if !strings.Contains(html, want) {
			t.Errorf("group lacks %s:\n%s", want, html)
		}
	}
	for _, position := range []string{positionFirst, positionMiddle, positionLast} {
		if !strings.Contains(html, `data-group-position="`+position+`"`) {
			t.Errorf("no child at %s:\n%s", position, html)
		}
	}
	if html := Root(element.Button(element.Text("Only"))).Element().Render(); !strings.Contains(html, `data-group-position="only"`) {
		t.Errorf("single child: %s", html)
	}
}

func TestChildrenKeepTheirOwnParts(t *testing.T) {
	child := element.Div().Element()
	child.AddAttribute("data-part", "root")
	html := Root(child).Element().Render()
	if !strings.Contains(html, `data-part="root"`) {
		t.Errorf("group overwrote its child's part:\n%s", html)
	}
}

func TestAttachedGrowAndOrientationReachTheChildren(t *testing.T) {
	html := views().Attached().Grow().OrientationVertical().Element().Render()
	for _, want := range []string{`data-attached="true"`, `data-grow="true"`, `data-orientation="vertical"`, `aria-orientation="vertical"`} {
		if !strings.Contains(html, want) {
			t.Errorf("group lacks %s:\n%s", want, html)
		}
	}
	for _, want := range []string{`data-group-attached="true"`, `data-group-grow="true"`, `data-group-orientation="vertical"`} {
		if strings.Count(html, want) != 3 {
			t.Errorf("not every child has %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := views().Orientation(ui.OrientationVertical).Element().Render()
	short := views().OrientationVertical().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, rule := range recipe.CSS(theme.Default) {
		assertValidCSS(t, rule)
	}
	for _, want := range []string{
		`.gomix-group__item[data-group-attached="true"][data-group-orientation="horizontal"][data-group-position="middle"]`,
		"margin-inline-start:-1px", "flex-grow:1",
	} {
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

func TestStyledChildKeepsItsUtilityClass(t *testing.T) {
	child := element.Button(element.Text("Day")).Element().Style(styles.Px(3))
	utility := child.GetData("classname")
	group := Root(child)
	components.ExtractCSS(group.Component())
	html := group.Element().Render()
	if !strings.Contains(html, "gomix-group__item "+utility) {
		t.Errorf("child lost its utility class %s:\n%s", utility, html)
	}
}
