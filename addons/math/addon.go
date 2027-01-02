package math

import (
	_ "embed"
	"sync"

	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/components"
)

// AddonName is the name the addon installs under.
const AddonName = "Math"

// cdnUrl is where KaTeX's files are loaded from, by version and file.
const cdnUrl = "https://cdn.jsdelivr.net/npm/katex@"

// typesetScript typesets the formulas on a page once KaTeX has loaded.
//
//go:embed math.js
var typesetScript string

// stylesheet lays formulas out before and after KaTeX typesets them.
//
//go:embed math.css
var stylesheet string

// registered keeps the addon's page styler from being registered twice;
// loaded is the KaTeX release the first Addon call chose.
var (
	registered sync.Once
	loaded     string
)

// Addon typesets formulas with KaTeX: the release given, such as "0.19.8",
// or Version when none is. Only pages that hold a formula load it.
func Addon(version ...string) gomix.AppParam {
	return func(app *gomix.Application) (scope gomix.Scope, fn func(params ...any)) {
		return gomix.WebScope, func(params ...any) {
			app.InstallAddon(AddonName)
			registered.Do(func() {
				loaded = release(version)
				components.RegisterPageStyler(mathPage)
			})
		}
	}
}
