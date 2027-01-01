package skeleton

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestSkeletonHidesItsContentWhileLoading(t *testing.T) {
	html := Root(element.Span().Element().Id("ada")).Element().Render()
	for _, want := range []string{`class="gomix-skeleton"`, "data-loading", `aria-busy="true"`, `data-variant="pulse"`, `id="ada"`} {
		if !strings.Contains(html, want) {
			t.Errorf("skeleton lacks %s:\n%s", want, html)
		}
	}
	if loaded := Root(element.Span().Element().Id("ada")).Loading(false).Element().Render(); strings.Contains(loaded, "data-loading") || strings.Contains(loaded, "aria-busy") {
		t.Errorf("loaded skeleton still loading:\n%s", loaded)
	}
}

func TestCircleAndText(t *testing.T) {
	circle := Circle().SizeLarge().VariantShine().Element().Render()
	for _, want := range []string{"gomix-skeleton__circle", `data-size="lg"`, `data-variant="shine"`, `aria-hidden="true"`} {
		if !strings.Contains(circle, want) {
			t.Errorf("circle lacks %s:\n%s", want, circle)
		}
	}
	text := Text(3).VariantStill().Element().Render()
	if strings.Count(text, "gomix-skeleton__line") != 3 || strings.Count(text, `data-variant="none"`) != 3 || !strings.Contains(text, `aria-hidden="true"`) {
		t.Errorf("text placeholder is not three still lines:\n%s", text)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	if long, short := Root().Variant(Shine).Element().Render(), Root().VariantShine().Element().Render(); long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	if long, short := Circle().Size(SizeXs).Variant(Still).Element().Render(), Circle().SizeExtraSmall().VariantStill().Element().Render(); long != short {
		t.Errorf("circle shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	checkCSS(t, recipe.CSS(theme.Default))
	all := pageCSS(t, Root().VariantShine())
	for _, want := range []string{"@keyframes gomix-skeleton-shine", "visibility:hidden"} {
		if !strings.Contains(all, want) {
			t.Errorf("page CSS lacks %s:\n%s", want, all)
		}
	}
}

// pageCSS is every rule a page holding component gets.
func pageCSS(t *testing.T, component components.IsComponent) string {
	t.Helper()
	return checkCSS(t, []string{components.PageStyles(theme.Default, component.Element().GetNode())})
}

// checkCSS fails on any rule that does not parse or holds an empty
// declaration, and returns the rules joined.
func checkCSS(t *testing.T, rules []string) string {
	t.Helper()
	for _, rule := range rules {
		if strings.Contains(rule, "pxpx") || strings.Contains(rule, "%!") || strings.Contains(rule, "infinity+") || strings.Contains(rule, "no-wrap") {
			t.Errorf("malformed value in %q", rule)
		}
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
	return strings.Join(rules, "\n")
}
