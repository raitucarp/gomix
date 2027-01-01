package inline_edit

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"strconv"
)

// RootComponent is an inline edit: its preview, its field and its buttons.
type RootComponent struct {
	element  *element.HtmlElement
	preview  *PreviewComponent
	field    fieldPart
	triggers []*TriggerComponent
	options  options
}

// Root renders an inline edit of parts: a Preview, an Input or a Textarea,
// and optionally a Control of triggers. A missing Preview or field is
// added.
func Root(parts ...components.IsComponent) *RootComponent {
	inlineEdit := &RootComponent{
		element: element.Div().Element(),
		options: options{Activation: ActivationFocus, Submit: SubmitBoth},
	}
	recipe.Part(inlineEdit.element, ui.RootPart)
	for _, part := range parts {
		switch part := part.(type) {
		case *PreviewComponent:
			inlineEdit.preview = part
		case fieldPart:
			inlineEdit.field = part
		case *ControlComponent:
			inlineEdit.triggers = append(inlineEdit.triggers, part.triggers...)
		}
	}
	if inlineEdit.preview == nil {
		inlineEdit.preview = Preview()
		inlineEdit.element.Children(inlineEdit.preview.element)
	}
	if inlineEdit.field == nil {
		inlineEdit.field = Input()
		inlineEdit.element.Children(inlineEdit.field.field())
	}
	for _, part := range parts {
		inlineEdit.element.Children(part.Element())
	}
	inlineEdit.attach()
	return inlineEdit
}

// attach (re)creates the behaviour with the current options.
func (inlineEdit *RootComponent) attach() {
	inlineEditData.Attach(inlineEdit.element, inlineEdit.options)
}

// DefaultValue sets the text the inline edit starts with.
func (inlineEdit *RootComponent) DefaultValue(text string) *RootComponent {
	inlineEdit.field.setValue(text)
	inlineEdit.preview.element.Children(element.Text(text))
	return inlineEdit
}

// Name names the field in the submitted form.
func (inlineEdit *RootComponent) Name(name string) *RootComponent {
	inlineEdit.field.field().AddAttribute("name", name)
	return inlineEdit
}

// Placeholder sets the text shown while the inline edit is empty.
func (inlineEdit *RootComponent) Placeholder(text string) *RootComponent {
	inlineEdit.options.Placeholder = text
	inlineEdit.field.field().AddAttribute("placeholder", text)
	inlineEdit.attach()
	return inlineEdit
}

// Label names the field for assistive technology, e.g. "Report title".
func (inlineEdit *RootComponent) Label(label string) *RootComponent {
	inlineEdit.field.field().Aria("label", label)
	inlineEdit.preview.element.Aria("label", label)
	return inlineEdit
}

// MaximumLength limits the text to length characters.
func (inlineEdit *RootComponent) MaximumLength(length int) *RootComponent {
	inlineEdit.field.field().AddAttribute("maxlength", strconv.Itoa(length))
	return inlineEdit
}

// Activation sets what starts editing from the preview: focus (the
// default), a click, a double click, or only an EditTrigger.
func (inlineEdit *RootComponent) Activation(activation Activation) *RootComponent {
	inlineEdit.options.Activation = activation
	inlineEdit.attach()
	return inlineEdit
}

// Submit sets what saves an edit: Enter and leaving the field (the
// default), only one of them, or only a SubmitTrigger.
func (inlineEdit *RootComponent) Submit(submit Submit) *RootComponent {
	inlineEdit.options.Submit = submit
	inlineEdit.attach()
	return inlineEdit
}

// DefaultEditing starts in edit mode.
func (inlineEdit *RootComponent) DefaultEditing() *RootComponent {
	inlineEdit.options.Editing = true
	inlineEdit.attach()
	return inlineEdit
}

// AutoResize grows the field with its text instead of filling the width.
func (inlineEdit *RootComponent) AutoResize() *RootComponent {
	inlineEdit.element.AddAttributeBool("data-autoresize")
	return inlineEdit
}

// Required requires text before the form submits.
func (inlineEdit *RootComponent) Required() *RootComponent {
	inlineEdit.field.field().AddAttributeBool("required")
	return inlineEdit
}

// Disabled keeps the text from being edited.
func (inlineEdit *RootComponent) Disabled() *RootComponent {
	inlineEdit.field.field().AddAttributeBool("disabled")
	inlineEdit.element.AddAttributeBool("data-disabled")
	for _, trigger := range inlineEdit.triggers {
		trigger.element.AddAttributeBool("disabled")
	}
	return inlineEdit
}

// ReadOnly shows the text without letting it be edited.
func (inlineEdit *RootComponent) ReadOnly() *RootComponent {
	inlineEdit.field.field().AddAttributeBool("readonly")
	inlineEdit.element.AddAttributeBool("data-readonly")
	return inlineEdit
}

// Invalid marks the text as failing validation.
func (inlineEdit *RootComponent) Invalid() *RootComponent {
	inlineEdit.field.field().Aria("invalid", "true")
	inlineEdit.element.AddAttributeBool("data-invalid")
	return inlineEdit
}

// Size sets the inline edit's size.
func (inlineEdit *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(inlineEdit.element, ui.KeySize, string(size))
	return inlineEdit
}

// Palette sets the colour of the field's focus ring.
func (inlineEdit *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(inlineEdit.element, palette)
	return inlineEdit
}

// Element returns the inline edit's element.
func (inlineEdit *RootComponent) Element() *element.HtmlElement { return inlineEdit.element }

// Component returns the inline edit for utility styles.
func (inlineEdit *RootComponent) Component() *components.Comp {
	return &components.Comp{El: inlineEdit.element}
}
