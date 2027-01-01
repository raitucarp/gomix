package navigationmenu

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/element"
)

// ContentComponent is an entry's panel of further links.
type ContentComponent struct {
	element *element.HtmlElement
}

// Content renders a panel. It is a popover, so it shows above the page and
// closes on Escape or a click elsewhere; the arrow keys, Home and End move
// between its links.
func Content(children ...components.IsComponent) *ContentComponent {
	theElement := element.Div().Element()
	recipe.Part(theElement, partContent)
	theElement.AddAttribute("popover", "auto")
	theElement.AddAttribute("data-state", "closed")
	contentBinding.Bind(theElement)

	// The links are a focus group of their own, on an element of their own,
	// since the panel already takes the content binding.
	links := element.Div().Element()
	recipe.Part(links, partLinkGroup)
	behavior.RovingFocus(links, behavior.RovingOptions{NoTypeahead: true})
	for _, child := range children {
		links.Children(child.Element())
	}
	theElement.Children(links)
	return &ContentComponent{element: theElement}
}

// Element returns the panel's element.
func (content *ContentComponent) Element() *element.HtmlElement { return content.element }
