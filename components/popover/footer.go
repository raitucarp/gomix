package popover

// FooterComponent holds the actions at the bottom of the popover.
type FooterComponent struct {
	element *HtmlElement
}

// Footer renders the actions at the bottom of the popover.
func Footer(children ...IsComponent) *FooterComponent {
	element := Div().Element()
	recipe.Part(element, partFooter)
	appendChildren(element, children)
	return &FooterComponent{element: element}
}

// Element returns the footer's element.
func (footer *FooterComponent) Element() *HtmlElement { return footer.element }

// Component returns the footer for utility styles.
func (footer *FooterComponent) Component() *Comp { return &Comp{El: footer.element} }
