package htmx

import (
	"fmt"

	"github.com/raitucarp/gomix"
)

// AddonName is the name the addon records on the app.
const AddonName = "htmx"

// cdnUrl is where a release of htmx is loaded from, by version.
const cdnUrl = "https://cdn.jsdelivr.net/npm/htmx.org@%s/dist/htmx.min.js"

// Addon loads htmx on every page: the release given, such as "2.0.11",
// or Version when none is.
func Addon(version ...string) gomix.AppParam {
	return func(app *gomix.Application) (scope gomix.Scope, fn func(params ...any)) {
		return gomix.WebScope, func(params ...any) {
			app.InstallAddon(AddonName)
			app.Apply(scope, gomix.Scripts(fmt.Sprintf(cdnUrl, release(version))))
		}
	}
}
