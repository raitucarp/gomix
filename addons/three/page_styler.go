package three

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"golang.org/x/net/html"
)

// threePage loads three.js on a page that holds a scene: the import map
// before the page's content, so it precedes every module script, and the
// scene script after it. It returns the stylesheet that sizes scenes.
// Other pages get nothing.
func threePage(_ *theme.Theme, root *html.Node) string {
	if !components.Uses(root, sceneAttribute) {
		return ""
	}
	components.PrependToPage(root, element.Script().Type("importmap").Content(importMapFor(loaded)))
	components.AppendToPage(root, element.Script().Type("module").Content(sceneScript))
	return stylesheet
}
