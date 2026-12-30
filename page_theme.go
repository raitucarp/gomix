package gomix

import "github.com/raitucarp/gomix/theme"

// PageTheme styles a page, and the pages under it, with its own theme in
// place of the app's (see Theme):
//
//	PageAt("/print", PageTheme(printTheme), PageComponent(printView))
func PageTheme(pageTheme *theme.Theme) AppParam {
	return func(app *Application) (scope Scope, fn func(params ...any)) {
		return PageScope, func(params ...any) {
			if len(params) > 0 {
				if page, ok := params[0].(*Page); ok {
					page.theme = pageTheme
				}
			}
		}
	}
}
