package diagram

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"golang.org/x/net/html"
)

// diagramPage adds the diagram settings and script to a page that holds a
// diagram, after its content, and returns the stylesheet that lays
// diagrams out. Other pages get nothing.
func diagramPage(_ *theme.Theme, root *html.Node) string {
	if !components.Uses(root, diagramAttribute) {
		return ""
	}
	settingsElement := element.Script().Type("application/json").Content(settingsFor(loaded, GraphvizVersion)).Element()
	settingsElement.AddAttributeBool(settingsAttribute)
	components.AppendToPage(root, settingsElement, element.Script().Content(drawScript))
	return stylesheet
}
