package blockquote

// CiteComponent is the name of a quotation's source.
type CiteComponent struct {
	element *HtmlElement
}

// Cite renders the name of the work quoted, or of who said it, in a cite
// element, for inside the caption.
func Cite(children ...IsComponent) *CiteComponent {
	element := Span().Element()
	element.ChangeTagName("cite")
	recipe.Part(element, partCite)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &CiteComponent{element: element}
}

// Element returns the cite element.
func (cite *CiteComponent) Element() *HtmlElement { return cite.element }

// Component returns the cite for utility styles.
func (cite *CiteComponent) Component() *Comp { return &Comp{El: cite.element} }
