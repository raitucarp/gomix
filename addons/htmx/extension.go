package htmx

import (
	"fmt"

	"github.com/raitucarp/gomix"
)

// Extension is an htmx extension, by the name hx-ext turns it on with.
type Extension string

// The extensions this package writes attributes for. Any other is
// Extension("name"), such as Extension("json-enc").
const (
	// ExtensionWebSocket opens a web socket, sends forms over it and swaps
	// in the HTML the server sends: ConnectSocket and SendToSocket.
	ExtensionWebSocket Extension = "ws"
	// ExtensionServerSentEvents opens a stream of server-sent events and
	// swaps in the HTML of its events: ConnectEventStream and
	// SwapOnServerEvent.
	ExtensionServerSentEvents Extension = "sse"
)

// extensionCdnUrl is where a release of an extension is loaded from, by
// name and version.
const extensionCdnUrl = "https://cdn.jsdelivr.net/npm/htmx-ext-%s@%s/dist/%s.min.js"

// extensionReleases are the releases ExtensionAddon loads: those this
// package was checked against. Any other extension loads its latest
// release for htmx 2.
var extensionReleases = map[Extension]string{
	ExtensionWebSocket:        "2.0.4",
	ExtensionServerSentEvents: "2.2.4",
}

// latestForHtmx2 is the release range of an extension not checked.
const latestForHtmx2 = "2"

// ExtensionAddon loads htmx extensions on every page, each once. It loads
// htmx as well when Addon has not; put it after Addon to choose htmx's
// release.
func ExtensionAddon(extensions ...Extension) gomix.AppParam {
	return func(app *gomix.Application) (scope gomix.Scope, fn func(params ...any)) {
		return gomix.WebScope, func(params ...any) {
			if !app.IsAddonActivated(AddonName) {
				app.Apply(scope, Addon())
			}
			for _, extension := range extensions {
				name := AddonName + "/" + string(extension)
				if app.IsAddonActivated(name) {
					continue
				}
				app.InstallAddon(name)
				release, checked := extensionReleases[extension]
				if !checked {
					release = latestForHtmx2
				}
				app.Apply(scope, gomix.Scripts(fmt.Sprintf(extensionCdnUrl, extension, release, extension)))
			}
		}
	}
}
