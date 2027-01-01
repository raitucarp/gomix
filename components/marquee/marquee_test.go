package marquee

import (
	"strings"
	"testing"
	"time"

	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestMarqueeRendersItsItemsTwice(t *testing.T) {
	html := Root(element.Text("Acme"), Item(element.Text("Globex"))).Label("Customers").Element().Render()
	for _, want := range []string{`class="gomix-marquee"`, `role="region"`, `aria-roledescription="marquee"`, `aria-label="Customers"`, `data-part="viewport"`, `data-part="content"`} {
		if !strings.Contains(html, want) {
			t.Errorf("marquee lacks %s:\n%s", want, html)
		}
	}
	if strings.Count(html, "Acme") != 2 || strings.Count(html, `data-part="item"`) != 4 || strings.Count(html, `data-part="group"`) != 2 {
		t.Errorf("want two copies of two items:\n%s", html)
	}
	clone := html[strings.Index(html, "data-clone"):]
	if !strings.Contains(html, `aria-hidden="true"`) || !strings.Contains(html, "inert") || !strings.Contains(clone, "Globex") {
		t.Errorf("copy is not hidden from assistive technology:\n%s", html)
	}
}

func TestDurationSetsTheLoopTime(t *testing.T) {
	html := Root(element.Text("Acme")).Duration(1500 * time.Millisecond).Element().Render()
	if !strings.Contains(html, "--gomix-marquee-duration:1.5s") {
		t.Errorf("duration not set:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root(element.Text("Acme")).Orientation(ui.OrientationVertical).Spacing(SpacingLg).Reverse().Paused().Edges().Element().Render()
	short := Root(element.Text("Acme")).OrientationVertical().SpacingLarge().Reverse().Paused().Edges().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-orientation="vertical"`, `data-spacing="lg"`, `data-reverse="true"`, `data-paused="true"`, `data-edges="true"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestAnimationsAreValidCSS(t *testing.T) {
	source, err := animations.ReadFile("animations/marquee.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"@keyframes gomix-marquee-horizontal", "animation-play-state: paused", "prefers-reduced-motion"} {
		if !strings.Contains(string(source), want) {
			t.Errorf("animations lack %s", want)
		}
	}
	assertValidRecipe(t, []string{string(source)})
}

func TestRecipeCSSIsValid(t *testing.T) {
	assertValidRecipe(t, recipe.CSS(theme.Default))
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
