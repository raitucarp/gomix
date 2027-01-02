package gomix

import (
	"encoding/json"
	"hash/fnv"
	"net/http"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
	"github.com/raitucarp/gomix/internal/generatedname"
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

// messageRendering is what a socket or stream renders components with: the
// app's theme and languages, and the language it says their phrases in.
type messageRendering struct {
	theme            *theme.Theme
	language         i18n.Language
	languages        []i18n.Language
	addressLanguages addressLanguages
}

// everyLanguage is the language of an encoding that reads the same in
// every language, as JSON does.
const everyLanguage i18n.Language = ""

// messageRendering is what the app's sockets and streams render components
// with, in the site's default language.
func (app *Application) messageRendering() messageRendering {
	languages := app.siteLanguages()
	return messageRendering{
		theme:            app.web.theme,
		language:         languages[0],
		languages:        languages,
		addressLanguages: app.web.addressLanguages,
	}
}

// connectionRendering is what a socket or stream opened by request renders
// components with: in the language of the request's path, as a page is. A
// page in another language opens its sockets and streams at the same
// addresses under its language's tag, /id/ws/rooms/1, as it does its
// links.
func (app *Application) connectionRendering(request *http.Request) messageRendering {
	rendering := app.messageRendering()
	return rendering.in(languageOf(request.URL.Path, rendering.languages))
}

// in is the rendering that says phrases in language.
func (rendering messageRendering) in(language i18n.Language) messageRendering {
	rendering.language = language
	return rendering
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

// encodeComponent renders a copy of component as a fragment is rendered,
// in the rendering's language, with the styles it needs kept apart: htmx
// swaps each element of a message into the page by its id, and a style
// element has none. The component itself is left as it was, so it can be
// rendered again in another language. Its names keep the numbers they were
// declared with, as a fragment's do.
func (rendering messageRendering) encodeComponent(component components.IsComponent) encodedMessage {
	copied := component.Element().Clone()
	root := copied.GetNode()
	translate(root, rendering.language, rendering.languages, rendering.addressLanguages)
	stylesheet := generatedname.Lasting(joinNonBlank([]string{
		components.PageStyles(rendering.theme, root),
		components.ExtractCSS(copied),
	}))
	encoded := encodedMessage{data: []byte(generatedname.Lasting(minifyPage(components.Render(copied))))}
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
