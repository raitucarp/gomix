package card

// MediaComponent is a card's picture, video or map, shown edge to edge
// above the content, or beside it in a horizontal card.
type MediaComponent struct {
	element *HtmlElement
}

// Media renders a card's media, such as an image, which fills it.
func Media(children ...IsComponent) *MediaComponent {
	element := Div().Element()
	recipe.Part(element, partMedia)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &MediaComponent{element: element}
}

// Element returns the media's element.
func (media *MediaComponent) Element() *HtmlElement { return media.element }
