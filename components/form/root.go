package form

// RootComponent is a form.
type RootComponent struct {
	element *HtmlElement
}

// Root renders a form holding children.
func Root(children ...IsComponent) *RootComponent {
	element := Form().Element()
	recipe.Part(element, RootPart)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &RootComponent{element: element}
}

// Action sets the address the fields are sent to.
func (form *RootComponent) Action(address string) *RootComponent {
	form.element.AddAttribute("action", address)
	return form
}

// Method sets how the fields are sent.
func (form *RootComponent) Method(method Method) *RootComponent {
	form.element.AddAttribute("method", string(method))
	return form
}

// Name names the form among the page's forms.
func (form *RootComponent) Name(name string) *RootComponent {
	form.element.AddAttribute("name", name)
	return form
}

// NoValidate sends the form without the browser checking its fields
// first, for a server that checks them itself.
func (form *RootComponent) NoValidate() *RootComponent {
	form.element.AddAttributeBool("novalidate")
	return form
}

// Gap sets the room between the fields, in spacing units.
func (form *RootComponent) Gap(units int) *RootComponent {
	form.element.Style(Gap(units))
	return form
}

// Element returns the form element.
func (form *RootComponent) Element() *HtmlElement { return form.element }

// Component returns the form for utility styles.
func (form *RootComponent) Component() *Comp { return &Comp{El: form.element} }
