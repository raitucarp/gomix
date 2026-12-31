package components

import (
	"strings"
	"sync"

	"github.com/raitucarp/gomix/theme"
	"golang.org/x/net/html"
)

// PageStyler returns the CSS a page needs for what its tree contains, or ""
// when it needs none. It may adjust the tree before it is rendered.
type PageStyler func(t *theme.Theme, root *html.Node) string

// PageStylesheets returns the stylesheets a page needs for what its tree
// contains, in the order they apply, or none. It may adjust the tree
// before it is rendered. Pages that need the same stylesheet share one
// file of it, which a browser loads once for all of them, so a stylesheet
// per part a page may use, such as one per component, lets pages share
// what they have in common.
type PageStylesheets func(t *theme.Theme, root *html.Node) []string

var pageStylers struct {
	sync.RWMutex
	list []PageStylesheets
}

// RegisterPageStyler adds a styler that every page runs before rendering.
// Packages that style components register one when they are imported.
func RegisterPageStyler(styler PageStyler) {
	RegisterPageStylesheets(func(t *theme.Theme, root *html.Node) []string {
		return []string{styler(t, root)}
	})
}

// RegisterPageStylesheets adds a styler that every page runs before
// rendering, which gives its CSS as stylesheets pages can share.
func RegisterPageStylesheets(styler PageStylesheets) {
	pageStylers.Lock()
	defer pageStylers.Unlock()
	pageStylers.list = append(pageStylers.list, styler)
}

// PageStylesheetsOf runs every registered styler on root and returns their
// stylesheets that hold any CSS, in the order the stylers were registered.
func PageStylesheetsOf(t *theme.Theme, root *html.Node) []string {
	pageStylers.RLock()
	defer pageStylers.RUnlock()
	var stylesheets []string
	for _, styler := range pageStylers.list {
		for _, stylesheet := range styler(t, root) {
			if strings.TrimSpace(stylesheet) != "" {
				stylesheets = append(stylesheets, stylesheet)
			}
		}
	}
	return stylesheets
}

// PageStyles runs every registered styler on root and joins their CSS.
func PageStyles(t *theme.Theme, root *html.Node) string {
	return strings.Join(PageStylesheetsOf(t, root), "\n")
}
