package popover

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// FooterComponent holds the actions at the bottom of the popover.
type FooterComponent struct {
	element *element.HtmlElement
}

// Footer renders the actions at the bottom of the popover.
func Footer(children ...components.IsComponent) *FooterComponent {
	element := element.Div().Element()
	recipe.Part(element, partFooter)
	appendChildren(element, children)
	return &FooterComponent{element: element}
}

// Element returns the footer's element.
func (footer *FooterComponent) Element() *element.HtmlElement { return footer.element }

// Component returns the footer for utility styles.
func (footer *FooterComponent) Component() *components.Comp {
	return &components.Comp{El: footer.element}
}
