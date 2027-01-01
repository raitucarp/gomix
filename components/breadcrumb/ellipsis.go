package breadcrumb

import (
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// Ellipsis renders an entry standing for pages left out of the trail. It
// is drawn as three dots and hidden from assistive technology, which reads
// the trail without it.
func Ellipsis() *ItemComponent {
	dots := element.Span(glyph.Render(ui.GlyphMore)).Element()
	recipe.Part(dots, partEllipsis)
	item := Item(dots)
	item.element.Aria("hidden", "true")
	return item
}
