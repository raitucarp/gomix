package image

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/raitucarp/gomix/value"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestImageLoadsLazily(t *testing.T) {
	html := Root("/cat.jpg", "A cat asleep").Element().Render()
	for _, want := range []string{"<span", `class="gomix-image"`, "<img", `src="/cat.jpg"`, `alt="A cat asleep"`, `loading="lazy"`, `decoding="async"`, `data-part="image"`} {
		if !strings.Contains(html, want) {
			t.Errorf("image lacks %s:\n%s", want, html)
		}
	}
	if strings.Contains(html, `data-part="fallback"`) {
		t.Errorf("fallback without asking:\n%s", html)
	}
}

func TestEagerDimensionsAndSources(t *testing.T) {
	html := Root("/hero.jpg", "").Eager().Dimensions(1200, 600).Sources(element.Sources().Width("/hero-600.jpg", 600).Width("/hero.jpg", 1200), element.Sizes().Otherwise(value.ViewportWidth(100))).Element().Render()
	for _, want := range []string{`loading="eager"`, `fetchpriority="high"`, `width="1200"`, `height="600"`, `srcset="/hero-600.jpg 600w, /hero.jpg 1200w"`, `sizes="100vw"`, `alt=""`} {
		if !strings.Contains(html, want) {
			t.Errorf("image lacks %s:\n%s", want, html)
		}
	}
}

func TestFallback(t *testing.T) {
	html := Root("/missing.jpg", "Missing").Fallback().Element().Render()
	if !strings.Contains(html, `data-part="fallback"`) || !strings.Contains(html, `data-glyph="image-off"`) || !strings.Contains(html, `aria-hidden="true"`) {
		t.Errorf("default fallback:\n%s", html)
	}
	custom := Root("/missing.jpg", "Missing").Fallback(element.Text("No picture")).Element().Render()
	if !strings.Contains(custom, "No picture") || strings.Contains(custom, "image-off") {
		t.Errorf("custom fallback:\n%s", custom)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root("/a.jpg", "A").FitContain().AspectRatioVideo().ShapeCircle().Element().Render()
	short := Root("/a.jpg", "A").FitContain().AspectRatioVideo().ShapeCircle().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-fit="contain"`, `data-aspect-ratio="16/9"`, `data-shape="circle"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestScriptIsEmbedded(t *testing.T) {
	if _, err := scripts.ReadFile("scripts/image-error.js"); err != nil {
		t.Error(err)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	assertValidRecipe(t, recipe.CSS(theme.Default))
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, want := range []string{"object-fit:contain", `[data-state="error"]`, "aspect-ratio"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}

// assertValidRecipe fails the test if a rule does not parse as CSS or has a
// declaration without a value.
func assertValidRecipe(t *testing.T, rules []string) {
	t.Helper()
	for _, rule := range rules {
		lexer := css.NewParser(parse.NewInputString(rule), false)
		for {
			grammar, _, data := lexer.Next()
			if grammar == css.ErrorGrammar {
				if err := lexer.Err(); err != nil && err.Error() != "EOF" {
					t.Errorf("invalid CSS %q: %v", rule, err)
				}
				break
			}
			if grammar == css.DeclarationGrammar && len(lexer.Values()) == 0 {
				t.Errorf("empty declaration %s in %q", data, rule)
			}
		}
	}
}
