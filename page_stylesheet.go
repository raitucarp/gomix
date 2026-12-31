package gomix

import (
	"strings"

	"github.com/raitucarp/gomix/components"
)

// sharedStylesheets returns the addresses of the stylesheets the page
// shares with other pages, in the order they apply: the layer order, the
// reset stylesheets, the utility base and the theme's variables; those of
// the components the page renders; and the global CSS the app adds. Each is
// a minified file named for its contents, so a browser loads it once for
// every page that needs it. It runs the page stylers, which may adjust
// root, so it comes before ownStylesheet.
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

// ownStylesheet returns the CSS of the page alone, which it writes inline
// after the shared stylesheets: the classes of its elements' utility
// styles. It turns those styles into classes.
func (page *Page) ownStylesheet(root components.IsComponent) string {
	return components.ExtractCSS(root)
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
