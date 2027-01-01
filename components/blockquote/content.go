package blockquote

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ContentComponent is the quoted words.
type ContentComponent struct {
	element *element.HtmlElement
}

// Content renders the quoted words in a blockquote element.
func Content(children ...components.IsComponent) *ContentComponent {
	element := element.Blockquote().Element()
	recipe.Part(element, partContent)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ContentComponent{element: element}
}

// Cite records the address of the quotation's source.
func (content *ContentComponent) Cite(address string) *ContentComponent {
	content.element.AddAttribute("cite", address)
	return content
}

// Element returns the blockquote element.
func (content *ContentComponent) Element() *element.HtmlElement { return content.element }
