package center

import (
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"strings"
	"testing"
)

func TestAbsoluteCentresInTheAncestor(t *testing.T) {
	html := Root(element.Text("Sold out")).AbsoluteBoth().Element().Render()
	for _, want := range []string{`class="gomix-center"`, `data-absolute="both"`, "Sold out"} {
		if !strings.Contains(html, want) {
			t.Errorf("absolute center lacks %s:\n%s", want, html)
		}
	}
}

func TestCenterStaysInTheFlowByDefault(t *testing.T) {
	if html := Root().Element().Render(); strings.Contains(html, "data-absolute") {
		t.Errorf("center is absolute without Absolute:\n%s", html)
	}
}

func TestAbsoluteShortcutsSetTheSameAttributesAsTheOption(t *testing.T) {
	for _, axis := range []Axis{AbsoluteHorizontal, AbsoluteVertical, AbsoluteBoth} {
		long := Root().Absolute(axis).Element().Render()
		short := map[Axis]*RootComponent{
			AbsoluteHorizontal: Root().AbsoluteHorizontal(),
			AbsoluteVertical:   Root().AbsoluteVertical(),
			AbsoluteBoth:       Root().AbsoluteBoth(),
		}[axis].Element().Render()
		if long != short || !strings.Contains(short, `data-absolute="`+string(axis)+`"`) {
			t.Errorf("shortcut for %s differs:\n%s\n%s", axis, long, short)
		}
	}
}

func TestAbsoluteRecipeCSS(t *testing.T) {
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, want := range []string{`[data-absolute="both"]`, "position:absolute", "margin-inline:auto", "margin-block:auto", "width:fit-content"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}
