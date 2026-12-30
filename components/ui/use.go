package ui

import (
	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/addons/alpinejs"
	"github.com/raitucarp/gomix/components/internal/behavior"
)

// AlpineVersion is the Alpine.js version Use installs.
const AlpineVersion = "3.x.x"

// Use installs what gomix components need in the browser: Alpine.js, its
// focus plugin, and the shared behaviours (focus groups, selection,
// anchored positioning). Add it once, in WebAddons.
func Use() gomix.AppParam {
	return func(app *gomix.Application) (gomix.Scope, func(params ...any)) {
		return gomix.WebScope, func(params ...any) {
			script, err := behavior.Script()
			if err != nil {
				panic("gomix: invalid behaviour script: " + err.Error())
			}
			app.Apply(gomix.WebScope, alpinejs.FocusPlugin(AlpineVersion))
			app.Apply(gomix.WebScope, alpinejs.Core(AlpineVersion))
			app.Apply(gomix.WebScope, gomix.JavaScripts(script))
		}
	}
}
