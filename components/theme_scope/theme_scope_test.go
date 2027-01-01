package themescope

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/minify/v2"
	minifycss "github.com/tdewolff/minify/v2/css"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func darkPreview() *RootComponent {
	badge := element.Span(element.Text("New")).Element()
	ui.SetPalette(badge, ui.PaletteGreen)
	return Root(element.Text("Preview"), components.Comp{El: badge}).ColorScheme(ColorSchemeDark).Palette(ui.PaletteTeal)
}

func TestScopeSetsSchemeAndPaletteAttributes(t *testing.T) {
	html := darkPreview().Element().Render()
	for _, want := range []string{`class="gomix-theme-scope"`, `data-color-scheme="dark"`, `data-palette="teal"`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root().ColorScheme(ColorSchemeLight).Palette(ui.PalettePurple).Transparent().Element().Render()
	short := Root().ColorSchemeLight().PalettePurple().Transparent().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestForcedSchemeWritesItsTokensInAScopeBlock(t *testing.T) {
	styles := schemeStyles(theme.Default, darkPreview().Element().GetNode())
	for _, want := range []string{
		"@layer gomix.tokens{",
		`@scope (.gomix-theme-scope[data-color-scheme="dark"]) to (.gomix-theme-scope[data-color-scheme="light"])`,
		":scope{", "color-scheme:dark", "--gomix-surface:", "--color-gray-dark-",
		`[data-palette="green"]{`, `[data-palette="teal"]{`, "--color-teal-dark-",
	} {
		if !strings.Contains(styles, want) {
			t.Errorf("scheme styles lack %s:\n%s", want, styles)
		}
	}
	if strings.Contains(styles, "light") && strings.Contains(styles, "color-scheme:light") {
		t.Errorf("a page with only dark scopes needs no light block:\n%s", styles)
	}
}

func TestPageWithoutForcedSchemeNeedsNoStyles(t *testing.T) {
	if styles := schemeStyles(theme.Default, Root(element.Text("Plain")).PaletteBlue().Element().GetNode()); styles != "" {
		t.Errorf("expected no styles, got:\n%s", styles)
	}
}

func TestSchemeStylesSurviveMinifying(t *testing.T) {
	styles := schemeStyles(theme.Default, darkPreview().Element().GetNode())
	minifier := minify.New()
	minifier.AddFunc("text/css", minifycss.Minify)
	minified, err := minifier.String("text/css", styles)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(minified, "@scope") || !strings.Contains(minified, "to (") && !strings.Contains(minified, "to(") {
		t.Errorf("minifying lost the scope block:\n%s", minified)
	}
	checkCSS(t, styles)
}

func TestRecipeCSSIsValid(t *testing.T) {
	for _, rule := range recipe.CSS(theme.Default) {
		checkCSS(t, rule)
	}
}

func checkCSS(t *testing.T, rule string) {
	t.Helper()
	if strings.Contains(rule, ":;") || strings.Contains(rule, ":}") {
		t.Errorf("empty declaration in %q", rule)
	}
	lexer := css.NewParser(parse.NewInputString(rule), false)
	for {
		grammar, _, _ := lexer.Next()
		if grammar == css.ErrorGrammar {
			if err := lexer.Err(); err != nil && err.Error() != "EOF" {
				t.Errorf("invalid CSS %q: %v", rule, err)
			}
			return
		}
	}
}
