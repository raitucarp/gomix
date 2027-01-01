package selectbox

import (
	"github.com/raitucarp/gomix/theme"
	"strings"
	"testing"
)

// pseudoElementRule is the first rule of the recipe's CSS for a
// pseudo-element, such as "::checkmark".
func pseudoElementRule(t *testing.T, pseudoElement string) string {
	t.Helper()
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	start := strings.Index(all, pseudoElement+"{")
	if start < 0 {
		t.Fatalf("recipe CSS has no %s rule:\n%s", pseudoElement, all)
	}
	return strings.ToLower(all[start : start+strings.Index(all[start:], "}")])
}

// drawsAGlyph reports what a pseudo-element's rule lacks to draw a glyph
// in place of the browser's own content.
func drawsAGlyph(t *testing.T, rule string) {
	t.Helper()
	for _, want := range []string{`content:""`, "mask-image:url(data:image/svg+xml,", "background-color:currentcolor"} {
		if !strings.Contains(rule, want) {
			t.Errorf("rule lacks %s: %s", want, rule)
		}
	}
}

// The native picker draws the select's own check glyph, not the browser's
// text tick.
func TestCheckmarkDrawsTheCheckGlyph(t *testing.T) {
	drawsAGlyph(t, pseudoElementRule(t, "::checkmark"))
}
