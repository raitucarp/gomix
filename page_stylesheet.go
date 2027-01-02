package gomix

import (
	"strings"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// sharedStylesheets returns the addresses of the stylesheets the page
// shares with other pages, in the order they apply: the layer order, the
// reset stylesheets, the utility base and the theme's variables; those of
// the components the page renders; and the global CSS the app adds. Each is
// a minified file named for its contents, so a browser loads it once for
// every page that needs it. It runs the page stylers, which may adjust
// root, so it comes before ownStylesheets.
func (page *Page) sharedStylesheets(root components.IsComponent) []string {
	base := joinNonBlank([]string{layerPrelude(page.resetStylesheets), utilityBaseLayer(), page.theme.RawCSS()})
	stylesheets := append([]string{base}, components.PageStylesheetsOf(page.theme, root.Element().GetNode())...)
	stylesheets = append(stylesheets, page.css)

	var addresses []string
	for _, stylesheet := range stylesheets {
		if strings.TrimSpace(stylesheet) != "" {
			addresses = append(addresses, share(stylesheetAsset, stylesheet))
		}
	}
	return addresses
}

// ownStylesheets returns the addresses of the page's own CSS, the classes
// of its elements' utility styles, which it links after the shared
// stylesheets. It is cut in two files: one for the frame around the page's
// main content, which every page with the same frame shares, and one for
// the main content, which the page shares with its copies in other
// languages. A page with no main element has one file. It turns those
// styles into classes.
func (page *Page) ownStylesheets(root components.IsComponent) []string {
	node := root.Element().GetNode()
	var stylesheets []string
	if content := mainContent(node); content != nil {
		parent, next := content.Parent, content.NextSibling
		parent.RemoveChild(content)
		stylesheets = append(stylesheets, components.ExtractCSS(root))
		parent.InsertBefore(content, next)
		stylesheets = append(stylesheets, components.ExtractCSS(element.CreateElementByNode(content)))
	} else {
		stylesheets = append(stylesheets, components.ExtractCSS(root))
	}

	var addresses []string
	for _, stylesheet := range stylesheets {
		if strings.TrimSpace(stylesheet) != "" {
			addresses = append(addresses, share(stylesheetAsset, stylesheet))
		}
	}
	return addresses
}

// joinNonBlank joins the parts that are not blank, one per line.
func joinNonBlank(parts []string) string {
	kept := make([]string, 0, len(parts))
	for _, part := range parts {
		if strings.TrimSpace(part) != "" {
			kept = append(kept, part)
		}
	}
	return strings.Join(kept, "\n")
}
