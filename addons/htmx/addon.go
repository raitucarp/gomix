package htmx

import (
	_ "embed"
	"fmt"
	"sync"

	"github.com/raitucarp/gomix"
)

// AddonName is the name the addon records on the app.
const AddonName = "htmx"

// cdnUrl is where a release of htmx is loaded from, by version.
const cdnUrl = "https://cdn.jsdelivr.net/npm/htmx.org@%s/dist/htmx.min.js"

// companion is gomix's htmx extension, for what the attributes of this
// package mean and htmx has no attribute for.
//
//go:embed companion.js
var companion string

// releases are the apps that load htmx, each with the release it loads,
// for ExtensionAddon to load the extensions of the same release.
var releases sync.Map

// Addon loads htmx on every page, with gomix's extension: the release
// given, such as "4.0.2", or Version when none is, checked against its
// integrity hash when it is Version. Put it before ExtensionAddon and any
// addon that loads htmx, such as the router, to choose the release.
func Addon(version ...string) gomix.AppParam {
	chosen := release(version)
	return func(app *gomix.Application) (scope gomix.Scope, fn func(params ...any)) {
		return gomix.WebScope, func(params ...any) {
			if _, loaded := releases.LoadOrStore(app, chosen); loaded {
				return
			}
			app.InstallAddon(AddonName)
			app.Apply(scope, gomix.Head(script(fmt.Sprintf(cdnUrl, chosen), chosen, coreIntegrity)))
			app.Apply(scope, gomix.JavaScripts(companion))
		}
	}
}

// releaseOf is the release of htmx app loads.
func releaseOf(app *gomix.Application) string {
	chosen, found := releases.Load(app)
	if !found {
		return Version
	}
	return chosen.(string)
}
