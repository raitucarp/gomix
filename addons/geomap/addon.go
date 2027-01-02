package geomap

import (
	_ "embed"
	"sync"

	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/components"
)

// AddonName is the name the addon installs under.
const AddonName = "Map"

// drawScript draws the maps on a page once MapLibre has loaded.
//
//go:embed draw.js
var drawScript string

// stylesheet sizes maps and their lists of places.
//
//go:embed map.css
var stylesheet string

// registered keeps the addon's page styler from being registered twice.
var registered sync.Once

// Addon draws maps with MapLibre GL JS. Only pages that hold a map load
// it.
func Addon() gomix.AppParam {
	return func(app *gomix.Application) (scope gomix.Scope, fn func(params ...any)) {
		return gomix.WebScope, func(params ...any) {
			app.InstallAddon(AddonName)
			registered.Do(func() {
				components.RegisterPageStyler(mapPage)
			})
		}
	}
}
