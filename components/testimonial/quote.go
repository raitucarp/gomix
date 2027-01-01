package testimonial

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// QuoteComponent is what the person said.
type QuoteComponent struct {
	element *element.HtmlElement
}

// Quote renders what the person said, as a blockquote.
func Quote(children ...components.IsComponent) *QuoteComponent {
	return &QuoteComponent{element: part(element.Blockquote().Element(), partQuote, children)}
}

// Element returns the quote's element.
func (quote *QuoteComponent) Element() *element.HtmlElement { return quote.element }
