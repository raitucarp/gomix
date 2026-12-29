package editable

import "strconv"

// RootComponent is an editable: its preview, its field and its buttons.
type RootComponent struct {
	element  *HtmlElement
	preview  *PreviewComponent
	field    fieldPart
	triggers []*TriggerComponent
	options  options
}

// Root renders an editable of parts: a Preview, an Input or a Textarea,
// and optionally a Control of triggers. A missing Preview or field is
// added.
func Root(parts ...IsComponent) *RootComponent {
	editable := &RootComponent{
		element: Div().Element(),
		options: options{Activation: ActivationFocus, Submit: SubmitBoth},
	}
	recipe.Part(editable.element, RootPart)
	for _, part := range parts {
		switch part := part.(type) {
		case *PreviewComponent:
			editable.preview = part
		case fieldPart:
			editable.field = part
		case *ControlComponent:
			editable.triggers = append(editable.triggers, part.triggers...)
		}
	}
	if editable.preview == nil {
		editable.preview = Preview()
		editable.element.Children(editable.preview.element)
	}
	if editable.field == nil {
		editable.field = Input()
		editable.element.Children(editable.field.field())
	}
	for _, part := range parts {
		editable.element.Children(part.Element())
	}
	editable.attach()
	return editable
}

// attach (re)creates the behaviour with the current options.
func (editable *RootComponent) attach() {
	editableData.Attach(editable.element, editable.options)
}

// DefaultValue sets the text the editable starts with.
func (editable *RootComponent) DefaultValue(text string) *RootComponent {
	editable.field.setValue(text)
	editable.preview.element.Children(Text(text))
	return editable
}

// Name names the field in the submitted form.
func (editable *RootComponent) Name(name string) *RootComponent {
	editable.field.field().AddAttribute("name", name)
	return editable
}

// Placeholder sets the text shown while the editable is empty.
func (editable *RootComponent) Placeholder(text string) *RootComponent {
	editable.options.Placeholder = text
	editable.field.field().AddAttribute("placeholder", text)
	editable.attach()
	return editable
}

// Label names the field for assistive technology, e.g. "Report title".
func (editable *RootComponent) Label(label string) *RootComponent {
	editable.field.field().Aria("label", label)
	editable.preview.element.Aria("label", label)
	return editable
}

// MaximumLength limits the text to length characters.
func (editable *RootComponent) MaximumLength(length int) *RootComponent {
	editable.field.field().AddAttribute("maxlength", strconv.Itoa(length))
	return editable
}

// Activation sets what starts editing from the preview: focus (the
// default), a click, a double click, or only an EditTrigger.
func (editable *RootComponent) Activation(activation Activation) *RootComponent {
	editable.options.Activation = activation
	editable.attach()
	return editable
}

// Submit sets what saves an edit: Enter and leaving the field (the
// default), only one of them, or only a SubmitTrigger.
func (editable *RootComponent) Submit(submit Submit) *RootComponent {
	editable.options.Submit = submit
	editable.attach()
	return editable
}

// DefaultEditing starts in edit mode.
func (editable *RootComponent) DefaultEditing() *RootComponent {
	editable.options.Editing = true
	editable.attach()
	return editable
}

// AutoResize grows the field with its text instead of filling the width.
func (editable *RootComponent) AutoResize() *RootComponent {
	editable.element.AddAttributeBool("data-autoresize")
	return editable
}

// Required requires text before the form submits.
func (editable *RootComponent) Required() *RootComponent {
	editable.field.field().AddAttributeBool("required")
	return editable
}

// Disabled keeps the text from being edited.
func (editable *RootComponent) Disabled() *RootComponent {
	editable.field.field().AddAttributeBool("disabled")
	editable.element.AddAttributeBool("data-disabled")
	for _, trigger := range editable.triggers {
		trigger.element.AddAttributeBool("disabled")
	}
	return editable
}

// ReadOnly shows the text without letting it be edited.
func (editable *RootComponent) ReadOnly() *RootComponent {
	editable.field.field().AddAttributeBool("readonly")
	editable.element.AddAttributeBool("data-readonly")
	return editable
}

// Invalid marks the text as failing validation.
func (editable *RootComponent) Invalid() *RootComponent {
	editable.field.field().Aria("invalid", "true")
	editable.element.AddAttributeBool("data-invalid")
	return editable
}

// Size sets the editable's size.
func (editable *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(editable.element, KeySize, string(size))
	return editable
}

// Palette sets the colour of the field's focus ring.
func (editable *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(editable.element, palette)
	return editable
}

// Element returns the editable's element.
func (editable *RootComponent) Element() *HtmlElement { return editable.element }

// Component returns the editable for utility styles.
func (editable *RootComponent) Component() *Comp { return &Comp{El: editable.element} }
