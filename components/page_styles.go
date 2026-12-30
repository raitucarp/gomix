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

var pageStylers struct {
	sync.RWMutex
	list []PageStyler
}

// RegisterPageStyler adds a styler that every page runs before rendering.
// Packages that style components, such as components/ui, register one when
// they are imported.
func RegisterPageStyler(styler PageStyler) {
	pageStylers.Lock()
	defer pageStylers.Unlock()
	pageStylers.list = append(pageStylers.list, styler)
}

// PageStyles runs every registered styler on root and joins their CSS.
func PageStyles(t *theme.Theme, root *html.Node) string {
	pageStylers.RLock()
	defer pageStylers.RUnlock()
	var css []string
	for _, styler := range pageStylers.list {
		if out := styler(t, root); out != "" {
			css = append(css, out)
		}
	}
	return strings.Join(css, "\n")
}
