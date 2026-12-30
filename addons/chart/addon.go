package chart

import (
	_ "embed"
	"sync"

	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/components"
)

// AddonName is the name the addon installs under.
const AddonName = "Chart"

// cdnUrl is where Chart.js is loaded from, by version.
const cdnUrl = "https://cdn.jsdelivr.net/npm/chart.js@"

// drawScript draws the charts on a page once Chart.js has loaded.
//
//go:embed draw.js
var drawScript string

// stylesheet sizes charts and their data tables.
//
//go:embed chart.css
var stylesheet string

// registered keeps the addon's page styler from being registered twice;
// loaded is the Chart.js release the first Addon call chose.
var (
	registered sync.Once
	loaded     string
)

// Addon draws charts with Chart.js: the release given, such as "4.6.4",
// or Version when none is. Only pages that hold a chart load it.
func Addon(version ...string) gomix.AppParam {
	return func(app *gomix.Application) (scope gomix.Scope, fn func(params ...any)) {
		return gomix.WebScope, func(params ...any) {
			app.InstallAddon(AddonName)
			registered.Do(func() {
				loaded = release(version)
				components.RegisterPageStyler(chartPage)
			})
		}
	}
}
