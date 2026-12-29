package gomix

// ResetStylesheets loads stylesheets, such as a CSS reset or normalize,
// into the reset cascade layer, below component styles and utilities.
// Unlike Stylesheets, which link them unlayered, this keeps their element
// rules (button, input, ...) from overriding component recipes.
func ResetStylesheets(url ...string) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return WebScope, func(params ...any) {
			app.web.resetStylesheets = appendUnique(app.web.resetStylesheets, url...)
		}
	}
}
