package gomix

import (
	"encoding/json"
	"hash/fnv"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
	"github.com/raitucarp/gomix/theme"
)

// The attribute that has htmx add a socket's styles to the page: its
// out-of-band swap appends the children of the element holding it to the
// page's head.
const (
	outOfBandSwapAttribute = "hx-swap-oob"
	appendToHead           = "beforeend:head"
)

// socketFrame is a message as a socket writes it: JSON, or the markup of a
// component.
type socketFrame struct {
	data []byte
	// styles is markup that adds the styles data needs to the page, sent
	// ahead of data the first time a socket sends it; stylesKey tells
	// those styles apart.
	styles    string
	stylesKey uint64
}

// socketRendering is what a socket renders components with: the app's
// theme and languages.
type socketRendering struct {
	theme            *theme.Theme
	languages        []i18n.Language
	addressLanguages addressLanguages
}

// socketRendering is what the app's sockets render components with.
func (app *Application) socketRendering() socketRendering {
	return socketRendering{
		theme:            app.web.theme,
		languages:        app.siteLanguages(),
		addressLanguages: app.web.addressLanguages,
	}
}

// frame encodes message: a component as its markup, anything else as
// JSON.
func (rendering socketRendering) frame(message any) (socketFrame, error) {
	component, isComponent := message.(components.IsComponent)
	if !isComponent {
		data, err := json.Marshal(message)
		return socketFrame{data: data}, err
	}
	return rendering.componentFrame(component), nil
}

// componentFrame renders component as a fragment is rendered, in the
// site's first language, with the styles it needs kept apart: htmx swaps
// each element of a message into the page by its id, and a style element
// has none.
func (rendering socketRendering) componentFrame(component components.IsComponent) socketFrame {
	root := component.Element().GetNode()
	translate(root, languageOf("/", rendering.languages), rendering.languages, rendering.addressLanguages)
	stylesheet := joinNonBlank([]string{
		components.PageStyles(rendering.theme, root),
		components.ExtractCSS(component),
	})
	frame := socketFrame{data: []byte(minifyPage(components.Render(component)))}
	if stylesheet == "" {
		return frame
	}
	holder := element.Div(element.Style(stylesheet))
	holder.Element().AddAttribute(outOfBandSwapAttribute, appendToHead)
	frame.styles = minifyPage(components.Render(holder))
	hash := fnv.New64a()
	hash.Write([]byte(stylesheet))
	frame.stylesKey = hash.Sum64()
	return frame
}
