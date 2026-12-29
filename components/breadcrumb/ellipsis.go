package breadcrumb

// Ellipsis renders an entry standing for pages left out of the trail. It
// is drawn as three dots and hidden from assistive technology, which reads
// the trail without it.
func Ellipsis() *ItemComponent {
	dots := Span(GlyphRender(GlyphMore)).Element()
	recipe.Part(dots, partEllipsis)
	item := Item(dots)
	item.element.Aria("hidden", "true")
	return item
}
