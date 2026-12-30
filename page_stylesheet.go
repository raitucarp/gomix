package gomix

import (
	"strings"

	"github.com/raitucarp/gomix/components"
)

// stylesheet returns the page's stylesheet: the layer order and reset
// stylesheets, the utility base, the theme's variables, the styles of the
// components the page renders, the global CSS and the page's utility styles,
// in that order. It turns the utility styles of root's elements into
// classes. The stylesheet is left as written: the page is minified as a
// whole once rendered, stylesheet included.
func (page *Page) stylesheet(root components.IsComponent) string {
	parts := []string{
		layerPrelude(page.resetStylesheets),
		utilityBaseLayer(),
		page.theme.RawCSS(),
		components.PageStyles(page.theme, root.Element().GetNode()),
		page.css,
		components.ExtractCSS(root),
	}
	return joinNonBlank(parts)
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
