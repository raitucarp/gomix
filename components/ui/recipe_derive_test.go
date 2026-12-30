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
