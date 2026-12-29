package googlefonts

import "github.com/raitucarp/gomix"

// Install links the family's stylesheet on every page.
func (f *googleFont) Install() gomix.AppParam {
	return func(app *gomix.Application) (scope gomix.Scope, fn func(params ...any)) {
		return gomix.WebScope, func(params ...any) {
			app.InstallAddon("Google Font: " + f.FamilyName())
			app.Apply(scope, gomix.Stylesheets(f.Link()))
		}
	}
}
