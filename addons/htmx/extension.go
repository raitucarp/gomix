package htmx

import (
	"fmt"

	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/element"
)

// Extension is an htmx extension, by the name of its file: hx-sse for
// ExtensionServerSentEvents.
type Extension string

// The extensions this package writes attributes for. Any other that
// htmx ships with is Extension("name"), such as Extension("preload").
const (
	// ExtensionWebSocket opens a web socket, sends forms over it and swaps
	// in the HTML the server sends: ConnectSocket and SendToSocket.
	ExtensionWebSocket Extension = "ws"
	// ExtensionServerSentEvents opens a stream of server-sent events and
	// swaps in the HTML of its events: ConnectEventStream,
	// SwapOnServerEvent and ServerEventOf.
	ExtensionServerSentEvents Extension = "sse"
	// ExtensionPrompt asks for the value Prompt sends.
	ExtensionPrompt Extension = "prompt"
)

// extensionCdnUrl is where an extension htmx ships with a release is
// loaded from, by release and extension.
const extensionCdnUrl = "https://cdn.jsdelivr.net/npm/htmx.org@%s/dist/ext/hx-%s.min.js"

// extensionIntegrities are the integrity hashes of the Version files of
// the extensions this package was checked against.
var extensionIntegrities = map[Extension]element.IntegrityHash{
	ExtensionWebSocket:        webSocketIntegrity,
	ExtensionServerSentEvents: eventSourceIntegrity,
	ExtensionPrompt:           promptIntegrity,
}

// ExtensionAddon loads htmx extensions on every page, each once, from
// the release of htmx the app loads; an extension is on once its script
// is loaded. It loads htmx as well when Addon has not; put it after Addon
// to choose htmx's release.
func ExtensionAddon(extensions ...Extension) gomix.AppParam {
	return func(app *gomix.Application) (scope gomix.Scope, fn func(params ...any)) {
		return gomix.WebScope, func(params ...any) {
			if !app.IsAddonActivated(AddonName) {
				app.Apply(scope, Addon())
			}
			chosen := releaseOf(app)
			for _, extension := range extensions {
				name := AddonName + "/" + string(extension)
				if app.IsAddonActivated(name) {
					continue
				}
				app.InstallAddon(name)
				address := fmt.Sprintf(extensionCdnUrl, chosen, extension)
				app.Apply(scope, gomix.Head(script(address, chosen, extensionIntegrities[extension])))
			}
		}
	}
}
