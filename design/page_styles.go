package design

import (
	"slices"
	"strings"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/theme"
	"golang.org/x/net/html"
)

func init() {
	components.RegisterPageStyler(pageStyles)
}

// pageStyles writes the stylesheet of the design system whose theme
// styles the page, on its root, and of each design system an element of
// the page applies, inside that element.
func pageStyles(page *theme.Theme, root *html.Node) string {
	var css []string
	if definition, found := byTheme(page); found {
		css = append(css, definition.stylesheet(page, rootScope))
	}
	var applied []string
	for node := range root.Descendants() {
		if node.Type != html.ElementNode {
			continue
		}
		for _, attribute := range node.Attr {
			if attribute.Key == Attribute && !slices.Contains(applied, attribute.Val) {
				applied = append(applied, attribute.Val)
			}
		}
	}
	slices.Sort(applied)
	for _, slug := range applied {
		if definition, found := bySlug(slug); found {
			css = append(css, definition.stylesheet(page, definition.scope()))
		}
	}
	return strings.Join(css, "\n")
}
