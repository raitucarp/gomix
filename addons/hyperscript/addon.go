package hyperscript

import (
	_ "embed"
	"fmt"

	"github.com/raitucarp/gomix"
)

// workerStart starts the worker extension's workers, which this release
// of hyperscript cannot start by itself: it gives each worker a script
// that loads hyperscript and defines the worker's functions.
//
//go:embed worker_start.js
var workerStart string

// AddonName is the name the addon records on the app.
const AddonName = "hyperscript"

// cdnUrl is where a file of hyperscript's release is loaded from.
const cdnUrl = "https://cdn.jsdelivr.net/npm/hyperscript.org@%s/dist/%s"

// Extension is a part of hyperscript loaded only by pages that use it.
type Extension string

// The extensions of hyperscript.
const (
	// ExtensionComponent loads NewComponent's elements of your own.
	ExtensionComponent Extension = "ext/component.min.js"
	// ExtensionEventSource loads NewEventSource's server-sent events.
	ExtensionEventSource Extension = "ext/eventsource.min.js"
	// ExtensionSocket loads NewSocket's web sockets.
	ExtensionSocket Extension = "ext/socket.min.js"
	// ExtensionWorker loads NewWorker's web workers.
	ExtensionWorker Extension = "ext/worker.min.js"
	// ExtensionTailwind loads the Tailwind strategies of Show and Hide.
	ExtensionTailwind Extension = "ext/tailwind.min.js"
	// ExtensionDebugger loads the debugger Breakpoint stops in.
	ExtensionDebugger Extension = "ext/hdb.min.js"
)

// Addon loads hyperscript on every page, with the extensions given.
// hyperscript reads the scripts of elements on the page when it loads;
// htmx and the router have it read the elements they add. Applying it
// again loads only extensions not loaded yet.
func Addon(extensions ...Extension) gomix.AppParam {
	return func(app *gomix.Application) (scope gomix.Scope, fn func(params ...any)) {
		return gomix.WebScope, func(params ...any) {
			if !app.IsAddonActivated(AddonName) {
				app.InstallAddon(AddonName)
				app.Apply(scope, gomix.Scripts(fmt.Sprintf(cdnUrl, Version, "_hyperscript.min.js")))
			}
			for _, extension := range extensions {
				name := AddonName + "/" + string(extension)
				if app.IsAddonActivated(name) {
					continue
				}
				app.InstallAddon(name)
				app.Apply(scope, gomix.Scripts(fmt.Sprintf(cdnUrl, Version, extension)))
				if extension == ExtensionWorker {
					app.Apply(scope, gomix.JavaScripts(workerStart))
				}
			}
		}
	}
}
