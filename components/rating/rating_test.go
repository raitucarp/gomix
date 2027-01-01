package rating

import (
	"html"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestStarsAreRadiosOfOneGroup(t *testing.T) {
	markup := render(Root().Name("score").DefaultValue(4).Label("Rate this recipe"))
	if count := strings.Count(markup, `type="radio" class="gomix-rating__input" data-scope="rating" data-part="input" name="score"`); count != 5 {
		t.Errorf("want 5 radios named score, got %d:\n%s", count, markup)
	}
	for _, want := range []string{`role="radiogroup"`, `aria-label="Rate this recipe"`, `value="4" aria-label="4 stars" checked`, `aria-label="1 star"`, `data-glyph="star"`, `data-palette="orange"`} {
		if !strings.Contains(markup, want) {
			t.Errorf("rating lacks %s:\n%s", want, markup)
		}
	}
	if strings.Count(markup, "checked") != 1 {
		t.Errorf("want exactly one checked radio:\n%s", markup)
	}
}

func TestUnnamedRatingStillGroupsItsStars(t *testing.T) {
	markup := render(Root())
	if strings.Count(markup, `name="gomix-rating-`) != 5 || render(Root()) != markup {
		t.Errorf("unnamed stars do not share a stable group name:\n%s", markup)
	}
}

func TestAllowHalfSplitsEachStar(t *testing.T) {
	markup := render(Root().Count(3).AllowHalf().DefaultValue(2.5))
	if strings.Count(markup, `type="radio"`) != 6 || strings.Count(markup, `data-half="start"`) != 3 || strings.Count(markup, `data-half="end"`) != 3 {
		t.Errorf("want three stars in six halves:\n%s", markup)
	}
	for _, want := range []string{`value="0.5" aria-label="0.5 stars"`, `value="2.5" aria-label="2.5 stars" checked`} {
		if !strings.Contains(markup, want) {
			t.Errorf("half rating lacks %s:\n%s", want, markup)
		}
	}
}

func TestReadOnlySubmitsItsScoreFromAHiddenField(t *testing.T) {
	markup := render(Root().Name("score").DefaultValue(3).ReadOnly())
	for _, want := range []string{`data-readonly`, `aria-readonly="true"`, `type="hidden" name="score" value="3"`} {
		if !strings.Contains(markup, want) {
			t.Errorf("read-only rating lacks %s:\n%s", want, markup)
		}
	}
	if strings.Count(markup, " disabled") != 5 {
		t.Errorf("read-only radios are not all disabled:\n%s", markup)
	}
}

func TestRequiredMarksTheFirstRadio(t *testing.T) {
	markup := render(Root().Required())
	if strings.Count(markup, " required") != 1 || !strings.Contains(markup, `value="1" aria-label="1 star" required`) {
		t.Errorf("required not on the first radio only:\n%s", markup)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := render(Root().Size(SizeLg).Palette(ui.PalettePink))
	short := render(Root().SizeLarge().PalettePink())
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-size="lg"`, `data-palette="pink"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	rules := recipe.CSS(theme.Default)
	assertValidCSS(t, rules)
	all := strings.Join(rules, "\n")
	for _, want := range []string{":has(~ * :checked)", ".gomix-rating:hover", "fill:currentColor", "width:0.5em", "margin-inline-start:-0.5em", "outline-width:2px}"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
	if strings.Contains(all, "overflow:overflow") {
		t.Error("the visually hidden radio keeps an invalid overflow value")
	}
}

// render renders a component with its attributes unescaped, so JSON options
// read as written.
func render(component components.IsComponent) string {
	return html.UnescapeString(component.Element().Render())
}

func assertValidCSS(t *testing.T, rules []string) {
	t.Helper()
	for _, rule := range rules {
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
		if strings.Contains(rule, ":;") || strings.Contains(rule, ":}") {
			t.Errorf("empty declaration in %q", rule)
		}
	}
}
