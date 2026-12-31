package site

// The site's typefaces: Inter for text and JetBrains Mono for code, each
// in the weights the site uses, loaded with one stylesheet apiece.
var (
	textFont = UseGoogleFontInter().Weights(400, 500, 600, 700, 800).DisplaySwap()
	codeFont = UseGoogleFontJetBrainsMono().Weights(400, 500, 700).DisplaySwap()
)

// siteTheme is the default theme with the site's typefaces first in its
// font stacks.
var siteTheme = ThemeExtend(ThemeDefault,
	ThemeFontSans(textFont.FamilyName(), "ui-sans-serif", "system-ui", "sans-serif"),
	ThemeFontMono(codeFont.FamilyName(), "ui-monospace", "SFMono-Regular", "Menlo", "monospace"),
)

// typefaces loads the site's typefaces on every page.
func typefaces() AppParam {
	return Stylesheets(textFont.Link(), codeFont.Link())
}
