package guide

// pageTheme gives one page a theme of its own: the default theme with
// parameters layered on top. The app's theme, set with Theme in Web, is
// for every page; this page parameter replaces it on the page it is given
// to, so the theming guide can load the Open Props tokens without adding
// them to every other page of the site.
func pageTheme(parameters ...ThemeParam) AppParam {
	ownTheme := ThemeExtend(ThemeDefault, parameters...)
	return func(application *Application) (Scope, func(arguments ...any)) {
		return PageScope, func(arguments ...any) {
			if len(arguments) == 0 {
				return
			}
			if page, isPage := arguments[0].(*Page); isPage {
				page.Theme(ownTheme)
			}
		}
	}
}
