package switchcontrol

// RootComponent is a switch with its label.
type RootComponent struct {
	element *HtmlElement
	input   *HtmlElement
}

// Root renders a switch labelled by its children. Without children, give
// it a label with a Field.
func Root(children ...IsComponent) *RootComponent {
	element := Div().Element()
	element.ChangeTagName("label")
	recipe.Part(element, RootPart)

	input := Input().Element()
	input.AddAttribute("type", "checkbox")
	input.Role("switch")
	recipe.Part(input, partInput)
	thumb := Span().Element()
	recipe.Part(thumb, partThumb)
	control := Span(input, thumb).Element()
	recipe.Part(control, partControl)
	element.Children(control)

	if len(children) > 0 {
		label := Span().Element()
		recipe.Part(label, partLabel)
		for _, child := range children {
			label.Children(child.Element())
		}
		element.Children(label)
	}
	return &RootComponent{element: element, input: input}
}

// Name sets the name the value is submitted under while the switch is on.
func (control *RootComponent) Name(name string) *RootComponent {
	control.input.AddAttribute("name", name)
	return control
}

// Value sets the value submitted while the switch is on; it is "on" when
// not set.
func (control *RootComponent) Value(value string) *RootComponent {
	control.input.AddAttribute("value", value)
	return control
}

// Checked turns the switch on when the page loads.
func (control *RootComponent) Checked() *RootComponent {
	control.input.AddAttributeBool("checked")
	return control
}

// Id sets the id of the switch input.
func (control *RootComponent) Id(identifier string) *RootComponent {
	control.input.AddAttribute("id", identifier)
	return control
}

// Required makes the form refuse to submit until the switch is on.
func (control *RootComponent) Required() *RootComponent {
	control.input.AddAttributeBool("required")
	return control
}

// Disabled disables the switch: it is dimmed, cannot be focused and is
// not submitted.
func (control *RootComponent) Disabled() *RootComponent {
	control.input.AddAttributeBool("disabled")
	control.element.AddAttributeBool("data-disabled")
	return control
}

// ReadOnly keeps the switch in its state while still submitting it.
func (control *RootComponent) ReadOnly() *RootComponent {
	CheckableReadOnly(control.input)
	control.element.AddAttributeBool("data-readonly")
	return control
}

// Invalid marks the switch as wrong: its track turns red and assistive
// technology announces it.
func (control *RootComponent) Invalid() *RootComponent {
	control.input.Aria("invalid", "true")
	control.element.AddAttributeBool("data-invalid")
	return control
}

// Variant sets the switch's look.
func (control *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(control.element, KeyVariant, string(variant))
	return control
}

// Size sets the size of the track, thumb and label.
func (control *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(control.element, KeySize, string(size))
	return control
}

// Palette sets the colour of the track while on, and of the focus ring.
func (control *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(control.element, palette)
	return control
}

// Element returns the switch's element.
func (control *RootComponent) Element() *HtmlElement { return control.element }

// Component returns the switch for utility styles.
func (control *RootComponent) Component() *Comp { return &Comp{El: control.element} }
