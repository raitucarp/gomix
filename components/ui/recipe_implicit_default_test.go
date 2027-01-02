package ui

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
)

var sizedBadge = NewRecipe("test-sized-badge",
	RecipeVariant(KeySize, "md", RootStyle(color("medium"))),
	RecipeVariant(KeySize, "lg", RootStyle(color("large"))),
	RecipeVariant(KeyVariant, "solid", RootStyle(color("solid")), PartStyle("label", color("solid label"))),
	RecipeImplicitDefault(KeySize, "md"),
	RecipeImplicitDefault(KeyVariant, "solid"),
)

func TestAnImplicitDefaultIsNotWritten(t *testing.T) {
	root := sizedBadge.Part(element.Span().Element(), RootPart)
	if root.GetAttribute("data-size") != "" {
		t.Errorf("the implicit default is written: %s", root.Render())
	}
	css := strings.Join(sizedBadge.CSS(theme.Default), "\n")
	assertValidCSS(t, css)
	if !strings.Contains(css, `.gomix-test-sized-badge:is([data-size="md"],:not([data-size])){color:medium}`) {
		t.Errorf("the default does not style a root without the attribute:\n%s", css)
	}
	if !strings.Contains(css, `.gomix-test-sized-badge[data-size="lg"]{color:large}`) {
		t.Errorf("another value lost its rule:\n%s", css)
	}
}

// A key styling a part other than the root is still written, since the
// part could not tell its root's unwritten default from an outer one's.
func TestAnImplicitDefaultStylingAPartIsWritten(t *testing.T) {
	root := sizedBadge.Part(element.Span().Element(), RootPart)
	if root.GetData("variant") != "solid" {
		t.Errorf("the default of a key styling a part is not written: %s", root.Render())
	}
}

var mark = NewRecipe("test-mark", RecipeBase(RootStyle(color("mark"))), RecipeClassesOnly())

func TestAPageDropsThePartAttributesOfARecipeFoundByClass(t *testing.T) {
	marked := mark.Part(element.Span().Element(), RootPart)
	root := element.Div(marked).Element()
	css := strings.Join(pageStylesheets(theme.Default, root.GetNode()), "\n")
	if !strings.Contains(css, ".gomix-test-mark{color:mark}") {
		t.Errorf("the recipe's stylesheet is missing:\n%s", css)
	}
	if marked.GetAttribute("data-scope") != "" || marked.GetAttribute("data-part") != "" || marked.GetAttribute("class") != "gomix-test-mark" {
		t.Errorf("the part keeps the attributes naming its recipe: %s", marked.Render())
	}
}
