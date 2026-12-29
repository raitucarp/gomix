// Package glyph holds the small icons components draw, such as the
// chevron of an accordion or the check of a checkbox. They come from an
// icon module (Lucide by default) and an app can replace any of them.
package glyph

import (
	"sync"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/icons"
)

// Name names a glyph.
type Name string

// Icon returns a new copy of an icon.
type Icon func() icons.IsIcon

var replacements struct {
	sync.RWMutex
	icons map[Name]Icon
}

// Replace makes components draw icon wherever they draw the glyph name.
func Replace(name Name, icon Icon) {
	replacements.Lock()
	defer replacements.Unlock()
	if replacements.icons == nil {
		replacements.icons = map[Name]Icon{}
	}
	replacements.icons[name] = icon
}

// Render returns the glyph as an SVG element sized to the surrounding text
// and hidden from assistive technology, since the component it decorates
// carries the meaning. It returns nil for an unknown name.
func Render(name Name) *element.HtmlElement {
	replacements.RLock()
	icon, ok := replacements.icons[name]
	replacements.RUnlock()
	if !ok {
		icon, ok = defaults[name]
	}
	if !ok {
		return nil
	}

	el := icon().Element()
	el.AddAttribute("width", "1em")
	el.AddAttribute("height", "1em")
	el.AddAttribute("aria-hidden", "true")
	el.AddAttribute("focusable", "false")
	el.AddAttribute("data-glyph", string(name))
	return el
}
