package diagram

import (
	_ "embed"
	"sync"

	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/components"
)

// AddonName is the name the addon installs under.
const AddonName = "Diagram"

// cdnUrl is where Mermaid is loaded from, and graphvizUrl Viz.js, by
// version.
const (
	cdnUrl      = "https://cdn.jsdelivr.net/npm/mermaid@"
	graphvizUrl = "https://cdn.jsdelivr.net/npm/@viz-js/viz@"
)

// drawScript draws the diagrams on a page.
//
//go:embed draw.js
var drawScript string

// stylesheet lays diagrams out before and after Mermaid draws them.
//
//go:embed diagram.css
var stylesheet string

// registered keeps the addon's page styler from being registered twice;
// loaded is the Mermaid release the first Addon call chose.
var (
	registered sync.Once
	loaded     string
)

// Addon draws diagrams with Mermaid, the release given, such as "13.0.0",
// or Version when none is, and DOT graphs with Graphviz. Only pages that
// hold a diagram load either, and only the one they use.
func Addon(version ...string) gomix.AppParam {
	return func(app *gomix.Application) (scope gomix.Scope, fn func(params ...any)) {
		return gomix.WebScope, func(params ...any) {
			app.InstallAddon(AddonName)
			registered.Do(func() {
				loaded = release(version)
				components.RegisterPageStyler(diagramPage)
			})
		}
	}
}
