package ui

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/theme"
)

// A derived recipe has the new variant, and the registered recipe keeps
// its own look.
func TestRecipeDeriveLeavesRegistration(t *testing.T) {
	original := NewRecipe("test-derive", RecipeBase(RootStyle(color("base"))))
	derived := original.Derive(RecipeVariant(KeyVariant, "ghost", RootStyle(color("ghost"))))
	if registered, _ := RecipeByName("test-derive"); registered != original {
		t.Fatal("Derive must not register the derived recipe")
	}
	if !strings.Contains(strings.Join(derived.CSS(theme.Default), "\n"), "ghost") {
		t.Error("the derived recipe lacks its new variant")
	}
	if strings.Contains(strings.Join(original.CSS(theme.Default), "\n"), "ghost") {
		t.Error("Derive changed the original recipe")
	}
}

// Every rule CSSWithin writes selects inside the scope, the root and its
// parts alike.
func TestRecipeCSSWithin(t *testing.T) {
	recipe := NewRecipe("test-within",
		RecipeBase(RootStyle(color("base")), PartStyle("icon", color("icon"))),
		RecipeVariant(KeySize, "sm", PartStyle("icon", color("small"))),
	)
	rules := recipe.CSSWithin(theme.Default, `[data-design="harbour"]`)
	if len(rules) != 3 {
		t.Fatalf("rules: %q", rules)
	}
	for _, rule := range rules {
		if !strings.HasPrefix(rule, `[data-design="harbour"] `) {
			t.Errorf("rule outside the scope: %s", rule)
		}
	}
	if strings.Join(recipe.CSSWithin(theme.Default, ""), "\n") != strings.Join(recipe.CSS(theme.Default), "\n") {
		t.Error("an empty scope must give the rules CSS gives")
	}
}
