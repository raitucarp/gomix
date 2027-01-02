package site

// colorSchemeToggle switches between light and dark; colorSchemeScript
// does the switching and remembers the choice. The moon shows in light
// mode and the sun in dark mode.
func colorSchemeToggle() IsComponent {
	toggle := IconButton("", Span(
		Icon(LuMoon()).FromStylesheet().Element().Style(moonStyle...),
		Icon(LuSun()).FromStylesheet().Element().Style(sunStyle...),
	)).LabelTranslation(SiteMessages.DarkMode()).VariantGhost()
	toggle.Element().AddAttributeBool("data-color-scheme-toggle")
	toggle.Element().AriaPressed(false)
	return toggle
}

var (
	moonStyle = []ApplyProp{Block(), In(SelectorParam("[aria-pressed=true]"), Hidden())}
	sunStyle  = []ApplyProp{Hidden(), In(SelectorParam("[aria-pressed=true]"), Block())}
)
