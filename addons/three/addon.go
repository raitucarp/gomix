package three

import (
	_ "embed"
	"sync"

	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/components"
)

// AddonName is the name the addon installs under.
const AddonName = "Three"

// cdnUrl is where three.js is loaded from, by version.
const cdnUrl = "https://cdn.jsdelivr.net/npm/three@"

// sceneScript builds the scenes on a page; it is a module that imports
// three.js through the page's import map.
//
//go:embed scene.js
var sceneScript string

// stylesheet sizes scenes.
//
//go:embed three.css
var stylesheet string

// registered keeps the addon's page styler from being registered twice;
// loaded is the three.js release the first Addon call chose.
var (
	registered sync.Once
	loaded     string
)

// Addon renders 3D scenes with three.js: the release given, such as
// "0.188.0", or Version when none is. Only pages that hold a scene load
// it.
func Addon(version ...string) gomix.AppParam {
	return func(app *gomix.Application) (scope gomix.Scope, fn func(params ...any)) {
		return gomix.WebScope, func(params ...any) {
			app.InstallAddon(AddonName)
			registered.Do(func() {
				loaded = release(version)
				components.RegisterPageStyler(threePage)
			})
		}
	}
}
