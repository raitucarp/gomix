package drawer

// TitleComponent is the drawer's heading, which names it.
type TitleComponent struct {
	element *HtmlElement
}

// Title renders the drawer's heading. The drawer is labelled by it.
func Title(children ...IsComponent) *TitleComponent {
	element := H2().Element()
	recipe.Part(element, partTitle)
	appendChildren(element, children)
	return &TitleComponent{element: element}
}

// Element returns the title's element.
func (title *TitleComponent) Element() *HtmlElement { return title.element }

// Component returns the title for utility styles.
func (title *TitleComponent) Component() *Comp { return &Comp{El: title.element} }
