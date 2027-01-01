package hero

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"

	"strings"
	"testing"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func launch() *RootComponent {
	return Root(
		Media(element.Span(element.Text("screenshot"))),
		Eyebrow(element.Text("Plan your week")),
		Title(element.Text("Every task in one calm place")),
		Description(element.Text("One list, ordered by what matters today.")),
		Actions(element.Span(element.Text("Start for free"))),
	)
}

func TestHeroWritesItsParts(t *testing.T) {
	html := launch().Element().Render()
	for _, want := range []string{
		"<section", "gomix-hero__content", "gomix-hero__eyebrow", "<h1", "gomix-hero__title",
		"gomix-hero__description", "gomix-hero__actions", "gomix-hero__media",
		`data-layout="centered"`, `data-size="md"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("hero lacks %s:\n%s", want, html)
		}
	}
}

// Media goes after the text, wherever it is given, so the text is read
// first and the split layout sets it at the end.
func TestMediaFollowsTheText(t *testing.T) {
	html := launch().Element().Render()
	if strings.Index(html, "gomix-hero__media") < strings.Index(html, "gomix-hero__actions") {
		t.Errorf("the media comes before the text:\n%s", html)
	}
	if strings.Index(html, "Plan your week") > strings.Index(html, "Every task") {
		t.Error("the parts lost their order")
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	if long, short := launch().Layout(LayoutSplit).Size(SizeLg).Palette(ui.PaletteTeal).Element().Render(), launch().LayoutSplit().SizeLarge().PaletteTeal().Element().Render(); long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	checkCSS(t, recipe.CSS(theme.Default))
}

// checkCSS fails on any rule that does not parse or holds an empty
// declaration.
func checkCSS(t *testing.T, rules []string) {
	t.Helper()
	for _, rule := range rules {
		if strings.Contains(rule, "pxpx") || strings.Contains(rule, "%!") {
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
}
