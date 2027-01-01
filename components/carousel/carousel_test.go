package carousel

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
	"github.com/raitucarp/gomix/theme"

	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func photos() *RootComponent {
	return Root(
		Item(element.Text("Harbour")),
		Item(element.Text("Market")),
		Item(element.Text("Old town")),
	).Label("Holiday photos")
}

func TestRendersTheCarouselPattern(t *testing.T) {
	html := photos().Element().RenderIn(i18n.English)
	for _, want := range []string{
		`role="region"`, `aria-roledescription="carousel"`, `aria-label="Holiday photos"`,
		`role="group"`, `aria-roledescription="slide"`, `aria-label="2 of 3"`,
		`aria-label="Previous slide"`, `aria-label="Next slide"`, `aria-label="Go to slide 3"`,
		`tabindex="0"`, `aria-live="polite"`, "x-cloak",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
	if got := strings.Count(html, `class="gomix-carousel__indicator"`); got != 3 {
		t.Errorf("%d indicators, want 3", got)
	}
	if strings.Count(html, `aria-current="true"`) != 1 {
		t.Errorf("first indicator not current alone:\n%s", html)
	}
}

func TestBehaviourAttributes(t *testing.T) {
	html := photos().Element().RenderIn(i18n.English)
	for _, want := range []string{
		`x-data="gomixCarousel({&#34;count&#34;:3,&#34;slidesPerPage&#34;:1})"`,
		`x-bind="itemGroup"`, `x-bind="previous"`, `x-bind="next"`, `x-bind="indicator"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
}

func TestAutoplayAddsAPauseButtonFirst(t *testing.T) {
	html := photos().Autoplay(5 * time.Second).Element().RenderIn(i18n.English)
	if !strings.Contains(html, `&#34;loop&#34;:true,&#34;autoplay&#34;:5000`) {
		t.Errorf("autoplay options missing:\n%s", html)
	}
	control := html[strings.Index(html, "gomix-carousel__control"):]
	if strings.Index(control, "autoplay-trigger") > strings.Index(control, "prev-trigger") {
		t.Errorf("pause button must come first:\n%s", html)
	}
	for _, want := range []string{`x-bind="autoplayTrigger"`, `data-glyph="pause"`, `data-glyph="play"`, `aria-label="Start slide rotation"`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
	if again := photos().Autoplay(time.Second).Autoplay(2 * time.Second).Element().RenderIn(i18n.English); strings.Count(again, `data-part="autoplay-trigger"`) != 1 {
		t.Errorf("pause button added twice:\n%s", again)
	}
}

func TestSlidesPerPageAndSpacingSetTheCustomProperties(t *testing.T) {
	element := photos().SlidesPerPage(2).Spacing(6).Element()
	if !strings.Contains(element.GetAttribute("x-data"), `"slidesPerPage":2`) {
		t.Errorf("slides per page not passed on: %s", element.GetAttribute("x-data"))
	}
	style := components.ExtractCSS(components.Component(element))
	for _, want := range []string{"--gomix-carousel-slides:2", "--gomix-carousel-spacing:calc(var(--spacing) * 6)"} {
		if !strings.Contains(style, want) {
			t.Errorf("style lacks %s: %s", want, style)
		}
	}
}

func TestOptionsSetTheirAttributes(t *testing.T) {
	html := photos().Loop().Vertical().HideIndicators().Element().RenderIn(i18n.English)
	for _, want := range []string{`&#34;loop&#34;:true`, `data-orientation="vertical"`, `gomix-carousel__indicator-group" data-scope="carousel" data-part="indicator-group" hidden=""`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := photos().Palette(ui.PaletteBlue).Element().RenderIn(i18n.English)
	short := photos().PaletteBlue().Element().RenderIn(i18n.English)
	if long != short || !strings.Contains(short, `data-palette="blue"`) {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestScriptDefinesTheBehaviour(t *testing.T) {
	if err := behavior.CheckScript(scripts, carouselData, itemGroupBinding, previousBinding, nextBinding, indicatorBinding, autoplayBinding, autoplayGlyphBinding); err != nil {
		t.Error(err)
	}
	if err := behavior.CheckMessages(scripts, carouselData, startRotationMessage, stopRotationMessage); err != nil {
		t.Error(err)
	}
	bundle, err := behavior.Script()
	if err != nil || !strings.Contains(bundle, "gomixCarousel") {
		t.Errorf("bundle lacks gomixCarousel: %v", err)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	for _, rule := range recipe.CSS(theme.Default) {
		if regexp.MustCompile(`[:;{]\s*;|:\s*}`).MatchString(rule) || strings.Contains(rule, "pxpx") {
			t.Errorf("empty or broken declaration in %q", rule)
		}
		lexer := css.NewParser(parse.NewInputString(rule), false)
		for {
			grammar, _, _ := lexer.Next()
			if grammar == css.ErrorGrammar {
				if err := lexer.Err(); err != nil && err.Error() != "EOF" {
					t.Errorf("invalid CSS %q: %v", rule, err)
				}
				break
			}
		}
	}
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, want := range []string{"scroll-snap-type:x var(--scroll-snap-strictness, proximity)", `:is(.gomix-carousel[data-orientation="vertical"] .gomix-carousel__item-group,.gomix-carousel__item-group[data-orientation="vertical"]){flex:1;min-height:calc(var(--spacing) * 0)`, "flex-direction:column;overflow-x:hidden", "scroll-snap-align:start", "calc(calc(100% - calc(var(--gomix-carousel-slides) - 1) * var(--gomix-carousel-spacing)) / var(--gomix-carousel-slides))"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}

func TestIndicatorsFollowTheStoppingPositions(t *testing.T) {
	html := photos().SlidesPerPage(2).Element().RenderIn(i18n.English)
	if strings.Count(html, `data-index="2" aria-label="Go to slide 3" x-bind="indicator" hidden=""`) != 1 {
		t.Errorf("the third indicator should be hidden with two slides to a page:\n%s", html)
	}
	if strings.Count(html, `hidden=""`) != 1 {
		t.Errorf("only the third indicator should be hidden:\n%s", html)
	}
}

func TestAutoplayGlyphsHideWithTheirAttribute(t *testing.T) {
	html := photos().Autoplay(time.Second).Element().RenderIn(i18n.English)
	if strings.Count(html, `data-part="autoplay-glyph"`) != 2 {
		t.Errorf("autoplay glyphs not marked:\n%s", html)
	}
	if css := strings.Join(recipe.CSS(theme.Default), "\n"); !strings.Contains(css, ".gomix-carousel__autoplay-glyph:is([hidden]){display:none}") {
		t.Errorf("hidden autoplay glyph still shows:\n%s", css)
	}
}
