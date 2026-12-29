package htmx

import (
	"fmt"

	"github.com/raitucarp/gomix"
)

// AddonName is the name the addon records on the app.
const AddonName = "htmx"

// cdnUrl is where a release of htmx is loaded from, by version.
const cdnUrl = "https://cdn.jsdelivr.net/npm/htmx.org@%s/dist/htmx.min.js"

// Addon loads the given release of htmx, such as "2.0.4", on every page.
func Addon(version string) gomix.AppParam {
	return func(app *gomix.Application) (scope gomix.Scope, fn func(params ...any)) {
		return gomix.WebScope, func(params ...any) {
			app.InstallAddon(AddonName)
			app.Apply(scope, gomix.Scripts(fmt.Sprintf(cdnUrl, version)))
		}
	}
}
