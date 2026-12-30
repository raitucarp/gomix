package ui

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/theme"
)

func color(c string) styles.ApplyProp { return styles.CSSProperty("color", c) }

func TestRecipeCSSOrder(t *testing.T) {
	r := NewRecipe("test-order",
		RecipeBase(
			RootStyle(color("base"), styles.Hover(color("hover"))),
			PartStyle("icon", color("icon")),
		),
		RecipeVariant(KeyVariant, "solid", RootStyle(color("solid"))),
		RecipeVariant(KeySize, "sm", PartStyle("icon", color("small"))),
		RecipeCompound(map[VariantKey]string{KeyVariant: "solid", KeySize: "sm"}, RootStyle(color("both"))),
		RecipeDefault(KeyVariant, "solid"),
	)
	out := strings.Join(r.CSS(theme.Default), "\n")

	assertValidCSS(t, out)
	assertOrder(t, out,
		".gomix-test-order{color:base}",
		".gomix-test-order:hover{color:hover}",
		".gomix-test-order__icon{color:icon}",
		`.gomix-test-order[data-variant="solid"]{color:solid}`,
		`:is(.gomix-test-order[data-size="sm"] .gomix-test-order__icon,.gomix-test-order__icon[data-size="sm"]){color:small}`,
		`.gomix-test-order[data-size="sm"][data-variant="solid"]{color:both}`,
	)
	if got := r.Keys(); len(got) != 2 || got[0] != KeyVariant || got[1] != KeySize {
		t.Errorf("Keys() = %v", got)
	}
}

func TestRecipeStateConditions(t *testing.T) {
	r := NewRecipe("test-state", RecipeBase(PartStyle("indicator", StateOpen(color("open")))))
	out := strings.Join(r.CSS(theme.Default), "\n")

	assertValidCSS(t, out)
	want := ".gomix-test-state__indicator:is([open], [data-open], [data-state=open]){color:open}"
	if !strings.Contains(out, want) {
		t.Errorf("want %s in:\n%s", want, out)
	}
}

func TestRecipeExtendReplacesRegistration(t *testing.T) {
	r := NewRecipe("test-extend", RecipeBase(RootStyle(color("a"))))
	extended := r.Extend(RecipeVariant(KeyVariant, "ghost", RootStyle(color("b"))))

	got, _ := RecipeByName("test-extend")
	if got != extended {
		t.Fatal("Extend must register the extended recipe")
	}
	if len(r.variants) != 0 {
		t.Error("Extend must not change the original recipe")
	}
	if out := strings.Join(got.CSS(theme.Default), ""); !strings.Contains(out, "color:a") || !strings.Contains(out, "color:b") {
		t.Errorf("extended recipe lost styles:\n%s", out)
	}
}

func TestTokenIsAStyleValue(t *testing.T) {
	out := strings.Join(styles.Rules(theme.Default, ".x", styles.BgColor(TokenPaletteSolid)), "")
	if !strings.Contains(out, "background-color:var(--gomix-palette-solid)") {
		t.Errorf("token not rendered as a value: %s", out)
	}
}
