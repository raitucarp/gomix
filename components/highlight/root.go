package highlight

// RootComponent is a text with its matches marked.
type RootComponent struct {
	element *HtmlElement
	text    string
	queries []string
	options matchOptions
}

// Root renders text, marking every case-sensitive match of the queries.
func Root(text string, queries ...string) *RootComponent {
	element := Span().Element()
	recipe.Part(element, RootPart)
	SetPalette(element, defaultPalette)
	highlight := &RootComponent{element: element, text: text, queries: queries}
	highlight.render()
	return highlight
}

// render splits the text around the matches, marking each one.
func (highlight *RootComponent) render() {
	node := highlight.element.GetNode()
	for node.FirstChild != nil {
		node.RemoveChild(node.FirstChild)
	}
	position := 0
	for _, found := range matches(highlight.text, highlight.queries, highlight.options) {
		if found[0] > position {
			highlight.element.Children(Text(highlight.text[position:found[0]]))
		}
		match := Span(Text(highlight.text[found[0]:found[1]])).Element()
		match.ChangeTagName("mark")
		recipe.Part(match, partMatch)
		highlight.element.Children(match)
		position = found[1]
	}
	if position < len(highlight.text) {
		highlight.element.Children(Text(highlight.text[position:]))
	}
}

// IgnoreCase matches the queries whatever their letter case.
func (highlight *RootComponent) IgnoreCase() *RootComponent {
	highlight.options.ignoreCase = true
	highlight.render()
	return highlight
}

// WholeWords matches the queries only as whole words, so "art" does not
// match inside "start".
func (highlight *RootComponent) WholeWords() *RootComponent {
	highlight.options.wholeWords = true
	highlight.render()
	return highlight
}

// FirstOnly marks only the first match.
func (highlight *RootComponent) FirstOnly() *RootComponent {
	highlight.options.firstOnly = true
	highlight.render()
	return highlight
}

// Variant sets the look of the matches.
func (highlight *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(highlight.element, KeyVariant, string(variant))
	return highlight
}

// Palette sets the colours of the matches.
func (highlight *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(highlight.element, palette)
	return highlight
}

// Element returns the highlighted text's element.
func (highlight *RootComponent) Element() *HtmlElement { return highlight.element }

// Component returns the highlighted text for utility styles.
func (highlight *RootComponent) Component() *Comp { return &Comp{El: highlight.element} }
