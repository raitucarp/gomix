package modern_normalize

import (
	"github.com/raitucarp/gomix"
)

const AddonName = "modern-normalize"

// version is the modern-normalize release the addon loads. It is pinned so
// pages do not change when a new release comes out.
const version = "3.0.1"

const cdnUrl = "https://cdn.jsdelivr.net/npm/modern-normalize@" + version + "/modern-normalize.min.css"

func Addon() gomix.AppParam {
	return func(app *gomix.Application) (scope gomix.Scope, fn func(params ...any)) {
		return gomix.WebScope, func(params ...any) {
			app.InstallAddon(AddonName)

			app.Apply(scope, gomix.ResetStylesheets(cdnUrl))
		}
	}
}
