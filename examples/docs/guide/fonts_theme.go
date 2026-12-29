package guide

// fontsTheme is the fonts guide's own theme: the default theme with a
// serif stack that starts with Lora, so the guide's fallback example runs
// on its page without changing the rest of the site.
var fontsTheme = pageTheme(ThemeFontSerif(UseGoogleFontLora().FamilyName(), "Georgia", "serif"))
