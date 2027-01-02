package ui

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	lu "github.com/raitucarp/gomix/icons/lucide"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/theme"
)

// glyphProperty is a style naming the check glyph as it is drawn when the
// style is made, as the select's native picker masks its checkmark.
func glyphProperty(style *styles.Style) styles.StyleProp {
	sum := sha256.Sum256([]byte(RenderGlyph(GlyphCheck).Render()))
	return styles.CSSProperty("--test-glyph", hex.EncodeToString(sum[:])[:12])(style)
}

// countedProperty is a style that counts how often it is made.
func countedProperty(made *atomic.Int64) styles.ApplyProp {
	return func(style *styles.Style) styles.StyleProp {
		made.Add(1)
		return styles.CSSProperty("--test-made", "yes")(style)
	}
}

// A glyph replaced after a recipe was compiled shows in its next rules,
// and replacing it back restores the first rules.
func TestCompiledRecipeFollowsReplaceGlyph(t *testing.T) {
	recipe := NewRecipe("test-compiled-glyph", RecipeBase(RootStyle(glyphProperty)))
	original := strings.Join(recipe.CSS(theme.Default), "\n")

	ReplaceGlyph(GlyphCheck, lu.LuX)
	defer ReplaceGlyph(GlyphCheck, lu.LuCheck)
	replaced := strings.Join(recipe.CSS(theme.Default), "\n")
	if replaced == original {
		t.Fatalf("the rules kept the glyph drawn before ReplaceGlyph:\n%s", replaced)
	}
	if want := strings.Join(recipe.compile(theme.Default, ""), "\n"); replaced != want {
		t.Errorf("rules after ReplaceGlyph = %s, want %s", replaced, want)
	}

	ReplaceGlyph(GlyphCheck, lu.LuCheck)
	if restored := strings.Join(recipe.CSS(theme.Default), "\n"); restored != original {
		t.Errorf("rules after restoring the glyph = %s, want %s", restored, original)
	}
}

// A recipe is compiled once for a theme and scope, and again for another
// theme, such as one a preset extends, or another scope.
func TestCompiledRecipeFollowsTheTheme(t *testing.T) {
	var made atomic.Int64
	recipe := NewRecipe("test-compiled-theme", RecipeBase(RootStyle(countedProperty(&made))))
	fresh := recipe.compile(theme.Default, "")
	made.Store(0)
	first := recipe.CSS(theme.Default)
	again := recipe.CSS(theme.Default)
	if made.Load() != 1 {
		t.Fatalf("compiling twice for one theme made the style %d times, want 1", made.Load())
	}
	if !slices.Equal(first, again) || !slices.Equal(first, fresh) {
		t.Errorf("the kept rules differ from a fresh compile: %q, %q", first, again)
	}

	other := theme.Extend(theme.Default, theme.Rename("test-other"))
	recipe.CSS(other)
	if made.Load() != 2 {
		t.Errorf("after compiling for another theme the style was made %d times, want 2", made.Load())
	}
	scoped := recipe.CSSWithin(theme.Default, `[data-design="test"]`)
	if made.Load() != 3 || !strings.HasPrefix(scoped[0], `[data-design="test"] `) {
		t.Errorf("compiling inside a scope: made %d times, rules %q", made.Load(), scoped)
	}
	extended := recipe.Extend(RecipeVariant(KeySize, "small", RootStyle(styles.CSSProperty("--test-size", "small"))))
	if rules := strings.Join(extended.CSS(theme.Default), "\n"); !strings.Contains(rules, "--test-size:small") {
		t.Errorf("an extended recipe got the rules of the original: %s", rules)
	}
}

// A caller may change the rules it gets without changing what the next
// caller gets.
func TestCompiledRecipeGivesEachCallerItsOwnRules(t *testing.T) {
	recipe := NewRecipe("test-compiled-copy", RecipeBase(RootStyle(styles.CSSProperty("--test", "kept"))))
	rules := recipe.CSS(theme.Default)
	want := slices.Clone(rules)
	rules[0] = "changed"
	_ = append(rules[:0], "appended")
	if got := recipe.CSS(theme.Default); !slices.Equal(got, want) {
		t.Errorf("rules = %q after a caller changed its copy, want %q", got, want)
	}
}

// Pages rendered in parallel compile recipes, and may replace a glyph,
// at the same time.
func TestCompiledRecipeIsSafeForParallelPages(t *testing.T) {
	recipe := NewRecipe("test-compiled-parallel", RecipeBase(RootStyle(glyphProperty)))
	want := recipe.compile(theme.Default, "")
	defer ReplaceGlyph(GlyphCheck, lu.LuCheck)
	var group sync.WaitGroup
	for worker := range 8 {
		group.Add(1)
		go func() {
			defer group.Done()
			for range 50 {
				if worker == 0 {
					ReplaceGlyph(GlyphCheck, lu.LuCheck)
				}
				if got := recipe.CSS(theme.Default); !slices.Equal(got, want) {
					t.Errorf("rules = %q, want %q", got, want)
					return
				}
			}
		}()
	}
	group.Wait()
}
