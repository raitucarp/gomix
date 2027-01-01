package gomix

import (
	"encoding/json"
	"hash/fnv"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
	"github.com/raitucarp/gomix/theme"
)

// The attribute that has htmx add a connection's styles to the page: its
// out-of-band swap appends the children of the element holding it to the
// page's head.
const (
	outOfBandSwapAttribute = "hx-swap-oob"
	appendToHead           = "beforeend:head"
)

// encodedMessage is a message as a socket or an event stream writes it:
// JSON, or the markup of a component.
type encodedMessage struct {
	data []byte
	// styles is markup that adds the styles data needs to the page, sent
	// ahead of data the first time a connection sends it; stylesKey tells
	// those styles apart.
	styles    string
	stylesKey uint64
}

// messageRendering is what a socket or stream renders components with: the app's
// theme and languages.
type messageRendering struct {
	theme            *theme.Theme
	languages        []i18n.Language
	addressLanguages addressLanguages
}

// messageRendering is what the app's sockets and streams render components with.
func (app *Application) messageRendering() messageRendering {
	return messageRendering{
		theme:            app.web.theme,
		languages:        app.siteLanguages(),
		addressLanguages: app.web.addressLanguages,
	}
}

// encode encodes message: a component as its markup, anything else as
// JSON.
func (rendering messageRendering) encode(message any) (encodedMessage, error) {
	component, isComponent := message.(components.IsComponent)
	if !isComponent {
		data, err := json.Marshal(message)
		return encodedMessage{data: data}, err
	}
	return rendering.encodeComponent(component), nil
}

// encodeComponent renders component as a fragment is rendered, in the
// site's first language, with the styles it needs kept apart: htmx swaps
// each element of a message into the page by its id, and a style element
// has none.
func (rendering messageRendering) encodeComponent(component components.IsComponent) encodedMessage {
	root := component.Element().GetNode()
	translate(root, languageOf("/", rendering.languages), rendering.languages, rendering.addressLanguages)
	stylesheet := joinNonBlank([]string{
		components.PageStyles(rendering.theme, root),
		components.ExtractCSS(component),
	})
	encoded := encodedMessage{data: []byte(minifyPage(components.Render(component)))}
	if stylesheet == "" {
		return encoded
	}
	holder := element.Div(element.Style(stylesheet))
	holder.Element().AddAttribute(outOfBandSwapAttribute, appendToHead)
	encoded.styles = minifyPage(components.Render(holder))
	hash := fnv.New64a()
	hash.Write([]byte(stylesheet))
	encoded.stylesKey = hash.Sum64()
	return encoded
}
