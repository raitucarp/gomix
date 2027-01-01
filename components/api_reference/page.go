package api_reference

import (
	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/components"
)

// PageAt adds a page at path that draws the app's own RestAPI, described
// when the page is drawn, so it is always the API as it is. params are
// the page's, such as PageTitle.
func PageAt(path gomix.LocationPath, params ...gomix.AppParam) gomix.AppParam {
	return func(app *gomix.Application) (gomix.Scope, func(params ...any)) {
		drawn := gomix.PageComponent(func(*gomix.Page) components.IsComponent {
			return Root(app.OpenAPIDocument())
		})
		return gomix.PageAt(path, append([]gomix.AppParam{drawn}, params...)...)(app)
	}
}
