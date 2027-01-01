package avatar

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestInitials(t *testing.T) {
	for name, want := range map[string]string{
		"Ada Lovelace":           "AL",
		"ada":                    "A",
		"Grace Brewster Hopper":  "GH",
		"  émile   zola ":        "ÉZ",
		"":                       "",
		"(Ada) Lovelace":         "AL",
		"Анна Каренина":          "АК",
		"李 小龙":                   "李小",
		"1337 crew":              "1C",
		"- -":                    "",
		"Jean-Luc Picard":        "JP",
		"O'Brien":                "O",
		"Dr. Martin Luther King": "DK",
	} {
		if got := Initials(name); got != want {
			t.Errorf("Initials(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestAvatarIsAnImageNamedAfterThePerson(t *testing.T) {
	html := Root("Ada Lovelace").Element().Render()
	for _, want := range []string{`class="gomix-avatar"`, `role="img"`, `aria-label="Ada Lovelace"`, `data-part="fallback"`, ">AL<"} {
		if !strings.Contains(html, want) {
			t.Errorf("avatar lacks %s:\n%s", want, html)
		}
	}
}

func TestImageIsDrawnOverTheInitials(t *testing.T) {
	html := Root("Ada Lovelace").Image("/ada.jpg").Element().Render()
	fallback, image := strings.Index(html, `data-part="fallback"`), strings.Index(html, `data-part="image"`)
	if fallback < 0 || image < fallback {
		t.Fatalf("the image must follow the fallback, to be drawn over it:\n%s", html)
	}
	for _, want := range []string{`src="/ada.jpg"`, `alt=""`, `loading="lazy"`} {
		if !strings.Contains(html, want) {
			t.Errorf("image lacks %s:\n%s", want, html)
		}
	}
}

func TestNamelessAvatarShowsAFigureAndIsDecorative(t *testing.T) {
	html := Root("").Element().Render()
	if !strings.Contains(html, `data-glyph="user"`) || !strings.Contains(html, `aria-hidden="true"`) || strings.Contains(html, `role="img"`) {
		t.Errorf("nameless avatar:\n%s", html)
	}
}

func TestIconReplacesTheInitials(t *testing.T) {
	html := Root("Acme").Icon(glyph.Render(glyph.Star)).Element().Render()
	if strings.Contains(html, ">A<") || !strings.Contains(html, `data-glyph="star"`) {
		t.Errorf("icon did not replace the initials:\n%s", html)
	}
}

func TestStatusIsShownAndNamed(t *testing.T) {
	html := Root("Ada Lovelace").Status(StatusOnline).Element().Render()
	if !strings.Contains(html, `data-status="online"`) || !strings.Contains(html, `aria-label="Ada Lovelace (online)"`) {
		t.Errorf("status missing:\n%s", html)
	}
}

func TestPaletteFromNameIsStable(t *testing.T) {
	first := Root("Ada Lovelace").PaletteFromName().Element().Render()
	if first != Root("Ada Lovelace").PaletteFromName().Element().Render() || !strings.Contains(first, "data-palette=") {
		t.Errorf("palette from name is not stable:\n%s", first)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root("Ada").Variant(Solid).Size(Size2xl).Shape(ShapeSquare).Palette(ui.PaletteBlue).Element().Render()
	short := Root("Ada").VariantSolid().SizeExtraExtraLarge().ShapeSquare().PaletteBlue().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-variant="solid"`, `data-size="2xl"`, `data-shape="square"`, `data-palette="blue"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestGroupShowsAtMostMaxAndCountsTheRest(t *testing.T) {
	html := Group(Root("Ada Lovelace"), Root("Alan Turing"), Root("Grace Hopper"), Root("Edsger Dijkstra")).Max(2).SizeLarge().Element().Render()
	if strings.Count(html, `class="gomix-avatar"`) != 3 {
		t.Errorf("want two avatars and a +2 avatar:\n%s", html)
	}
	for _, want := range []string{`role="group"`, `aria-label="2 more"`, ">+2<", `data-size="lg"`} {
		if !strings.Contains(html, want) {
			t.Errorf("group lacks %s:\n%s", want, html)
		}
	}
	if strings.Contains(html, "Grace Hopper") {
		t.Errorf("hidden avatar rendered:\n%s", html)
	}
}

func TestFirstOnTopStacksAvatarsDownwards(t *testing.T) {
	html := Group(Root("Ada Lovelace"), Root("Alan Turing")).StackingFirstOnTop().Element().Render()
	if !strings.Contains(html, "z-index:2") || !strings.Contains(html, "z-index:1") {
		t.Errorf("first-on-top stacking lacks z-index:\n%s", html)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	assertValidRecipe(t, recipe.CSS(theme.Default))
	assertValidRecipe(t, groupRecipe.CSS(theme.Default))
	all := strings.Join(append(recipe.CSS(theme.Default), groupRecipe.CSS(theme.Default)...), "\n")
	for _, want := range []string{".gomix-avatar__image", ".gomix-avatar-group", "object-fit:cover", `[data-shape="square"]`} {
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

func TestFailedPictureScriptIsEmbedded(t *testing.T) {
	if _, err := scripts.ReadFile("scripts/avatar-image-error.js"); err != nil {
		t.Error(err)
	}
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	if !strings.Contains(all, `[data-state="error"]`) {
		t.Errorf("recipe CSS does not hide a failed picture:\n%s", all)
	}
}
