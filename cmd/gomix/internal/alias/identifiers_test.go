package alias

import (
	"strings"
	"testing"
)

func TestCamel(t *testing.T) {
	for in, want := range map[string]string{
		"data_display":       "DataDisplay",
		"modern-normalize":   "ModernNormalize",
		"components/layout":  "ComponentsLayout",
		"accordion":          "Accordion",
		"theme/presets/open": "ThemePresetsOpen",
	} {
		if got := camel(in); got != want {
			t.Errorf("camel(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestWords(t *testing.T) {
	for in, want := range map[string]string{
		"FaBrand500px":         "Fa Brand500px",
		"UseGoogleFontABeeZee": "Use Google Font A Bee Zee",
		"HTMLElement":          "HTML Element",
		"Text2xl":              "Text2xl",
	} {
		if got := strings.Join(words(in), " "); got != want {
			t.Errorf("words(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestJoinPrefix(t *testing.T) {
	for _, c := range [][3]string{
		{"Alpine", "Alpine", "Alpine"},
		{"Alpine", "Core", "AlpineCore"},
		{"Alpine", "CollapsePlugin", "AlpineCollapsePlugin"},
		{"Htmx", "Htmx", "Htmx"},
		{"Htmx", "Addon", "HtmxAddon"},
		{"GoogleFont", "UseGoogleFontAbel", "UseGoogleFontAbel"},
		{"GoogleFont", "FontAbel", "GoogleFontAbel"},
		{"Fa", "FaBrandAndroid", "FaBrandAndroid"},
		{"Fa", "Fade", "FaFade"},
		// A digit ends the prefix word too: icon sets name icons Bs0Circle.
		{"Bs", "Bs0Circle", "Bs0Circle"},
		{"Bs", "Bs123", "Bs123"},
		{"Ri", "Ri24HoursFill", "Ri24HoursFill"},
		{"Bs", "Bsod", "BsBsod"},
	} {
		if got := joinPrefix(c[0], c[1]); got != c[2] {
			t.Errorf("joinPrefix(%q, %q) = %q, want %q", c[0], c[1], got, c[2])
		}
	}
}

func TestPrefixed(t *testing.T) {
	for _, c := range [][3]string{
		{"Html", "Caption", "HtmlCaption"},
		{"Html", "HtmlCaption", "HtmlCaption"},
		{"Accordion", "AccordionItem", "AccordionItem"},
		{"ComponentsAccordion", "AccordionItem", "ComponentsAccordionItem"},
		{"ComponentsIcon", "Icon", "ComponentsIcon"},
		{"Bs", "Bs0Circle", "Bs0Circle"},
		{"Css", "Cssish", "CssCssish"},
	} {
		if got := prefixed(c[0], c[1]); got != c[2] {
			t.Errorf("prefixed(%q, %q) = %q, want %q", c[0], c[1], got, c[2])
		}
	}
}
