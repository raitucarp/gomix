package design

import (
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/theme"
	"github.com/raitucarp/gomix/value"
)

// tokenSystem is a design system with something of every kind tokens hold.
func tokenSystem(name string) *Definition {
	return System(name,
		ColorScale("brand", "#0e7490"),
		Settings(
			theme.FontSans("Inter", "system-ui", "sans-serif"),
			theme.Variable(theme.Radius, "card", "0.75rem"),
			theme.Variable(theme.Shadow, "card", "0 1px 3px 0 rgb(0 0 0 / 0.1), inset 0 1px 2px -1px #00000033"),
			theme.Variable(theme.Ease, "snap", "cubic-bezier(0.2, 0, 0, 1)"),
			theme.Variable(theme.Animate, "pulse", "pulse 2s infinite"),
		),
		TextStyle("heading", value.Rem[float64](2.5), Weight(700), LineHeight(1.1), LetterSpacing(value.Em[float64](-0.02))),
		Role(ui.TokenSurface, FromScale("brand", 25)),
		Role(ui.TokenInk, LightDark("#111111", "#eeeeee")),
		DefaultPalette("brand"),
		Mode("compact",
			Settings(theme.Variable(theme.Radius, "card", "0.25rem")),
			Role(ui.TokenEdge, LightDark("#000000", "#ffffff")),
		),
	)
}

// roleOf returns the colours an imported design system gives a role.
func roleOf(definition *Definition, token ui.Token) (RoleValue, bool) {
	definition.build()
	for _, role := range definition.parts.roles {
		if role.token == token {
			return role.value, true
		}
	}
	return RoleValue{}, false
}

// A token file read back sets the same scales, settings, text styles,
// roles and default palette.
func TestTokensRoundTrip(t *testing.T) {
	original := tokenSystem("Round Trip")
	data, err := original.Tokens()
	if err != nil {
		t.Fatal(err)
	}
	copied := System("Copy", Tokens(data))
	want, got := original.Theme().Variables(), copied.Theme().Variables()
	for _, check := range []struct {
		namespace theme.Namespace
		class     string
	}{
		{theme.Color, "brand-25"}, {theme.Color, "brand-dark-alpha-700"}, {theme.Radius, "card"},
		{theme.Text, "heading"}, {theme.Text, "heading--font-weight"}, {theme.Text, "heading--line-height"},
		{theme.Text, "heading--letter-spacing"}, {theme.Animate, "pulse"}, {theme.Ease, "snap"},
	} {
		if got[check.namespace][check.class] != want[check.namespace][check.class] {
			t.Errorf("%s %s: got %q, want %q", check.namespace, check.class, got[check.namespace][check.class], want[check.namespace][check.class])
		}
	}
	if got[theme.Font]["sans"] != "Inter, system-ui, sans-serif" {
		t.Errorf("font: %q", got[theme.Font]["sans"])
	}
	if shadow := got[theme.Shadow]["card"]; shadow != "0px 1px 3px 0px #0000001a, inset 0px 1px 2px -1px #00000033" {
		t.Errorf("shadow: %q", shadow)
	}
	if surface, _ := roleOf(copied, ui.TokenSurface); surface.light != "var(--color-brand-25)" {
		t.Errorf("surface: %+v", surface)
	}
	if copied.parts.defaultPalette != "brand" {
		t.Errorf("default palette: %q", copied.parts.defaultPalette)
	}
}

// A resolver document read back sets dark mode and the modes as well.
func TestResolverRoundTrip(t *testing.T) {
	data, err := tokenSystem("Resolver Trip").Resolver()
	if err != nil {
		t.Fatal(err)
	}
	copied := System("Resolver Copy", Tokens(data))
	surface, _ := roleOf(copied, ui.TokenSurface)
	if surface.light != "var(--color-brand-25)" || surface.dark != "var(--color-brand-dark-25)" {
		t.Errorf("surface: %+v", surface)
	}
	if ink, _ := roleOf(copied, ui.TokenInk); ink.light != "#111111" || ink.dark != "#eeeeee" {
		t.Errorf("ink: %+v", ink)
	}
	if len(copied.parts.modes) != 1 || copied.parts.modes[0].name != "compact" {
		t.Fatalf("modes: %+v", copied.parts.modes)
	}
	compact := copied.parts.modes[0].parts
	if variables := theme.CreateTheme("", compact.themeParams...).Variables(); variables[theme.Radius]["card"] != "0.25rem" {
		t.Errorf("compact radius: %v", variables[theme.Radius])
	}
	if len(compact.roles) != 1 || compact.roles[0].value.light != "#000000" || compact.roles[0].value.dark != "#ffffff" {
		t.Errorf("compact roles: %+v", compact.roles)
	}
}

// Every token Tokens writes has a value and a type, its own or its
// group's, and no name the format forbids.
func TestTokensFollowTheFormat(t *testing.T) {
	data, _ := tokenSystem("Format").Tokens()
	var document map[string]any
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	tokens, err := flatten(document)
	if err != nil {
		t.Fatal(err)
	}
	if len(tokens.order) < 50 {
		t.Fatalf("only %d tokens", len(tokens.order))
	}
	for _, key := range tokens.order {
		token := tokens.byPath[key]
		if token.kind == "" {
			t.Errorf("%s has no type", key)
		}
		for _, name := range token.path {
			if strings.ContainsAny(name, ".{}") || strings.HasPrefix(name, "$") {
				t.Errorf("%s has a forbidden name", key)
			}
		}
	}
}

// Tokens from a tool such as Penpot go by type, named after their path.
func TestTokensFromATool(t *testing.T) {
	data := []byte(`{
		"Core": {
			"Brand Primary": {"$type": "color", "$value": "#FF0000"},
			"spacing-md": {"$type": "spacing", "$value": "16"},
			"corner": {"$type": "borderRadius", "$value": 6},
			"motion": {"$type": "duration", "$value": {"value": 200, "unit": "ms"}}
		},
		"typo": {
			"Heading": {"$type": "typography", "$value": {"fontFamily": "Inter", "fontSize": "24", "fontWeight": "bold", "lineHeight": 1.2}}
		}
	}`)
	variables := System("Tool", Tokens(data)).Theme().Variables()
	for _, check := range []struct {
		namespace   theme.Namespace
		class, want string
	}{
		{theme.Color, "core-brand-primary", "#FF0000"},
		{theme.Custom, "core-spacing-md", "16px"},
		{theme.Radius, "core-corner", "6px"},
		{theme.Custom, "core-motion", "200ms"},
		{theme.Text, "typo-heading", "24px"},
		{theme.Text, "typo-heading--font-weight", "700"},
		{theme.Text, "typo-heading--font-family", "Inter"},
	} {
		if got := variables[check.namespace][check.class]; got != check.want {
			t.Errorf("%s %s: got %q, want %q", check.namespace, check.class, got, check.want)
		}
	}
}

// References in both forms, $root, $extends and inherited types all read.
func TestTokenReferences(t *testing.T) {
	data := []byte(`{
		"color": {
			"$type": "color",
			"ink": {"$root": {"$value": "#101010"}, "soft": {"$value": "{color.ink.$root}"}},
			"line": {"$value": {"$ref": "#/color/ink/$root/$value"}}
		},
		"base": {"$type": "dimension", "gap": {"$value": {"value": 4, "unit": "px"}}},
		"wide": {"$extends": "{base}", "edge": {"$type": "dimension", "$value": {"value": 2, "unit": "rem"}}},
		"shadow": {"$type": "shadow", "card": {"$value": {"offsetX": {"value": 0, "unit": "px"}, "offsetY": {"value": 1, "unit": "px"}, "blur": {"value": 2, "unit": "px"}, "spread": {"value": 0, "unit": "px"}, "color": "{color.ink}"}}}
	}`)
	variables := System("References", Tokens(data)).Theme().Variables()
	for _, check := range []struct {
		namespace   theme.Namespace
		class, want string
	}{
		{theme.Color, "ink", "#101010"},
		{theme.Color, "ink-soft", "var(--color-ink)"},
		{theme.Color, "line", "var(--color-ink)"},
		{theme.Custom, "wide-gap", "4px"},
		{theme.Custom, "wide-edge", "2rem"},
		{theme.Shadow, "card", "0px 1px 2px 0px var(--color-ink)"},
	} {
		if got := variables[check.namespace][check.class]; got != check.want {
			t.Errorf("%s %s: got %q, want %q", check.namespace, check.class, got, check.want)
		}
	}
}

// A resolver document read from files finds the sources beside it.
func TestTokensFile(t *testing.T) {
	files := fstest.MapFS{
		"design/harbour.resolver.json": {Data: []byte(`{
			"version": "2025.10",
			"sets": {"base": {"sources": [{"$ref": "base.tokens.json"}]}},
			"modifiers": {"theme": {"contexts": {"light": [], "dark": [{"$ref": "dark.tokens.json"}]}, "default": "light"},
				"density": {"contexts": {"comfortable": [], "compact": [{"spacing": {"$type": "dimension", "gap": {"$value": {"value": 2, "unit": "px"}}}}]}, "default": "comfortable"}},
			"resolutionOrder": [{"$ref": "#/sets/base"}, {"$ref": "#/modifiers/theme"}, {"$ref": "#/modifiers/density"}]
		}`)},
		"design/base.tokens.json": {Data: []byte(`{"color": {"$type": "color", "paper": {"$value": "#fafafa"}, "night": {"$value": "#101010"}}, "role": {"$type": "color", "surface": {"$value": "{color.paper}"}}}`)},
		"design/dark.tokens.json": {Data: []byte(`{"role": {"$type": "color", "surface": {"$value": "{color.night}"}}}`)},
	}
	definition := System("Files", TokensFile(files, "design/harbour.resolver.json"))
	if surface, _ := roleOf(definition, ui.TokenSurface); surface.light != "var(--color-paper)" || surface.dark != "var(--color-night)" {
		t.Errorf("surface: %+v", surface)
	}
	if len(definition.parts.modes) != 1 || definition.parts.modes[0].name != "compact" {
		t.Errorf("modes: %+v", definition.parts.modes)
	}
}

// What cannot be read comes back as an error, and Tokens panics on it.
func TestTokensErrors(t *testing.T) {
	for name, data := range map[string]string{
		"not JSON":          `{`,
		"missing reference": `{"color": {"$type": "color", "ink": {"$value": "{color.missing}"}}}`,
		"wrong value":       `{"color": {"$type": "color", "ink": {"$value": 12}}}`,
		"file reference":    `{"version": "2025.10", "sets": {"base": {"sources": [{"$ref": "base.json"}]}}, "resolutionOrder": [{"$ref": "#/sets/base"}]}`,
		"no version":        `{"resolutionOrder": []}`,
		"empty modifier":    `{"version": "2025.10", "modifiers": {"theme": {"contexts": {}}}, "resolutionOrder": [{"$ref": "#/modifiers/theme"}]}`,
	} {
		if _, err := ReadTokens([]byte(data)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	defer func() {
		if recover() == nil {
			t.Error("Tokens did not panic")
		}
	}()
	Tokens([]byte(`{`))
}
