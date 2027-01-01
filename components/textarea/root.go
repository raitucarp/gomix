package textarea

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"strconv"
)

// RootComponent is a multi-line text field.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders a textarea.
func Root() *RootComponent {
	textarea := &RootComponent{element: element.TextArea().Element()}
	recipe.Part(textarea.element, ui.RootPart)
	return textarea
}

// Name sets the name the text is submitted under.
func (textarea *RootComponent) Name(name string) *RootComponent {
	textarea.element.AddAttribute("name", name)
	return textarea
}

// Value sets the initial text.
func (textarea *RootComponent) Value(text string) *RootComponent {
	node := textarea.element.GetNode()
	for node.FirstChild != nil {
		node.RemoveChild(node.FirstChild)
	}
	textarea.element.Children(element.Text(text))
	return textarea
}

// Placeholder sets the hint shown while the textarea is empty. It is not a
// label: give the textarea one with a Field.
func (textarea *RootComponent) Placeholder(text string) *RootComponent {
	textarea.element.AddAttribute("placeholder", text)
	return textarea
}

// Rows sets the visible height in lines of text.
func (textarea *RootComponent) Rows(lines int) *RootComponent {
	textarea.element.AddAttribute("rows", strconv.Itoa(lines))
	return textarea
}

// MaxLength sets the longest text, in characters.
func (textarea *RootComponent) MaxLength(characters int) *RootComponent {
	textarea.element.AddAttribute("maxlength", strconv.Itoa(characters))
	return textarea
}

// Id sets the textarea's id.
func (textarea *RootComponent) Id(identifier element.ElementIdentifier) *RootComponent {
	textarea.element.AddAttribute("id", string(identifier))
	return textarea
}

// Required makes the form refuse to submit while the textarea is empty.
func (textarea *RootComponent) Required() *RootComponent {
	textarea.element.AddAttributeBool("required")
	return textarea
}

// Disabled disables the textarea: it is dimmed, cannot be focused and is
// not submitted.
func (textarea *RootComponent) Disabled() *RootComponent {
	textarea.element.AddAttributeBool("disabled")
	return textarea
}

// ReadOnly lets the text be selected and submitted but not changed.
func (textarea *RootComponent) ReadOnly() *RootComponent {
	textarea.element.AddAttributeBool("readonly")
	return textarea
}

// Invalid marks the text as wrong: the border turns red and assistive
// technology announces it.
func (textarea *RootComponent) Invalid() *RootComponent {
	textarea.element.Aria("invalid", "true")
	textarea.element.AddAttributeBool("data-invalid")
	return textarea
}

// Resize sets the direction the user may drag to resize the textarea.
func (textarea *RootComponent) Resize(mode ResizeMode) *RootComponent {
	textarea.element.AddAttribute("data-resize", string(mode))
	return textarea
}

// Autoresize grows and shrinks the textarea with its text instead of
// scrolling.
func (textarea *RootComponent) Autoresize() *RootComponent {
	textarea.element.AddAttributeBool(autoresizeAttribute)
	return textarea
}

// Variant sets the textarea's look.
func (textarea *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(textarea.element, ui.KeyVariant, string(variant))
	return textarea
}

// Size sets the textarea's padding and text size.
func (textarea *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(textarea.element, ui.KeySize, string(size))
	return textarea
}

// Palette sets the colour of the focus ring.
func (textarea *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(textarea.element, palette)
	return textarea
}

// Element returns the textarea's element.
func (textarea *RootComponent) Element() *element.HtmlElement { return textarea.element }

// Component returns the textarea for utility styles.
func (textarea *RootComponent) Component() *components.Comp {
	return &components.Comp{El: textarea.element}
}
