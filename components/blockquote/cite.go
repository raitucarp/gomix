package blockquote

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// CiteComponent is the name of a quotation's source.
type CiteComponent struct {
	element *element.HtmlElement
}

// Cite renders the name of the work quoted, or of who said it, in a cite
// element, for inside the caption.
func Cite(children ...components.IsComponent) *CiteComponent {
	element := element.Span().Element()
	element.ChangeTagName("cite")
	recipe.Part(element, partCite)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &CiteComponent{element: element}
}

// Element returns the cite element.
func (cite *CiteComponent) Element() *element.HtmlElement { return cite.element }

// Component returns the cite for utility styles.
func (cite *CiteComponent) Component() *components.Comp { return &components.Comp{El: cite.element} }
