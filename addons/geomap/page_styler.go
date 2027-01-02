package geomap

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"golang.org/x/net/html"
)

// mapPage loads MapLibre on a page that holds a map, after its content,
// and returns the stylesheet that sizes maps. Other pages get nothing.
func mapPage(_ *theme.Theme, root *html.Node) string {
	if !components.Uses(root, mapAttribute) {
		return ""
	}
	components.AppendToPage(root,
		element.Link().Rel(element.RelStylesheet).Href(stylesheetAddress).
			Integrity(stylesheetIntegrity).CrossOrigin(element.CrossOriginAnonymous),
		element.Script().Src(scriptAddress).
			Integrity(scriptIntegrity).CrossOrigin(element.CrossOriginAnonymous),
		element.Script().Content(drawScript),
	)
	return stylesheet
}
