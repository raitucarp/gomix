package pin_input

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"strconv"
)

// RootComponent is a pin input: a row of one-character cells.
type RootComponent struct {
	element     *element.HtmlElement
	length      int
	name        string
	label       string
	value       string
	placeholder string
	kind        Type
	masked      bool
	oneTimeCode bool
	disabled    bool
	readOnly    bool
	required    bool
	invalid     bool
	options     options
}

// Root renders a pin input of four numeric cells.
func Root() *RootComponent {
	pin := &RootComponent{element: element.Div().Element(), length: 4, kind: Numeric, options: options{Type: Numeric}}
	recipe.Part(pin.element, ui.RootPart)
	pin.element.Role("group")
	pin.render()
	return pin
}

// render (re)creates the cells and the behaviour from the options.
func (pin *RootComponent) render() {
	root := pin.element.GetNode()
	for child := root.FirstChild; child != nil; child = root.FirstChild {
		root.RemoveChild(child)
	}
	characters := []rune(pin.value)
	for index := range pin.length {
		pin.element.Children(pin.cell(index, characters))
	}
	if pin.label != "" {
		pin.element.Aria("label", pin.label)
	}
	pinInputData.Attach(pin.element, pin.options)
}

// cell renders the cell at index, holding its character of the default
// value. Without JavaScript each cell is a one-character field of its own.
func (pin *RootComponent) cell(index int, characters []rune) *element.HtmlElement {
	cell := element.Input().Type(element.TextInputType).Element()
	recipe.Part(cell, partInput)
	if pin.masked {
		cell.AddAttribute("type", "password")
	}
	cell.AddAttribute("data-index", strconv.Itoa(index))
	cell.AddAttribute("maxlength", "1")
	cell.AddAttribute("pattern", patterns[pin.kind])
	cell.AddAttribute("autocomplete", "off")
	if pin.kind == Numeric {
		cell.AddAttribute("inputmode", "numeric")
	}
	if index == 0 && pin.oneTimeCode {
		cell.AddAttribute("autocomplete", "one-time-code")
	}
	if pin.name != "" {
		cell.AddAttribute("name", pin.name)
	}
	if index < len(characters) {
		cell.AddAttribute("value", string(characters[index]))
	}
	if pin.placeholder != "" {
		cell.AddAttribute("placeholder", pin.placeholder)
	}
	if pin.kind == Numeric {
		cell.AriaTranslation("label", messages.Messages.DigitOf(index+1, pin.length))
	} else {
		cell.AriaTranslation("label", messages.Messages.CharacterOf(index+1, pin.length))
	}
	if pin.disabled {
		cell.AddAttributeBool("disabled")
	}
	if pin.readOnly {
		cell.AddAttributeBool("readonly")
	}
	if pin.required {
		cell.AddAttributeBool("required")
	}
	if pin.invalid {
		cell.Aria("invalid", "true")
	}
	cellBinding.Bind(cell)
	return cell
}

// Length sets the number of cells.
func (pin *RootComponent) Length(cells int) *RootComponent {
	pin.length = max(1, cells)
	pin.render()
	return pin
}

// Name names the field in the submitted form.
func (pin *RootComponent) Name(name string) *RootComponent {
	pin.name = name
	pin.render()
	return pin
}

// Label names the group of cells for assistive technology, e.g.
// "Verification code"; each cell is announced as one character of it.
func (pin *RootComponent) Label(label string) *RootComponent {
	pin.label = label
	pin.render()
	return pin
}

// DefaultValue fills the cells with a code when the page loads.
func (pin *RootComponent) DefaultValue(code string) *RootComponent {
	pin.value = code
	pin.render()
	return pin
}

// Placeholder shows a character, such as "○", in each empty cell.
func (pin *RootComponent) Placeholder(character string) *RootComponent {
	pin.placeholder = character
	pin.render()
	return pin
}

// Type sets the kind of character the cells accept: Numeric (the
// default), Alphabetic or Alphanumeric.
func (pin *RootComponent) Type(kind Type) *RootComponent {
	if _, known := patterns[kind]; !known {
		kind = Numeric
	}
	pin.kind = kind
	pin.options.Type = kind
	pin.render()
	return pin
}

// Mask hides the characters as they are typed, as a password field does.
func (pin *RootComponent) Mask() *RootComponent {
	pin.masked = true
	pin.render()
	return pin
}

// OneTimeCode lets the browser offer a one-time code received by text
// message or email, filling every cell at once.
func (pin *RootComponent) OneTimeCode() *RootComponent {
	pin.oneTimeCode = true
	pin.render()
	return pin
}

// AutoSubmit submits the form as soon as every cell is filled.
func (pin *RootComponent) AutoSubmit() *RootComponent {
	pin.options.AutoSubmit = true
	pin.render()
	return pin
}

// Required makes every cell required.
func (pin *RootComponent) Required() *RootComponent {
	pin.required = true
	pin.render()
	return pin
}

// Disabled disables the cells.
func (pin *RootComponent) Disabled() *RootComponent {
	pin.disabled = true
	pin.element.AddAttributeBool("data-disabled")
	pin.render()
	return pin
}

// ReadOnly lets the code be read and copied but not changed.
func (pin *RootComponent) ReadOnly() *RootComponent {
	pin.readOnly = true
	pin.render()
	return pin
}

// Invalid marks the code as failing validation.
func (pin *RootComponent) Invalid() *RootComponent {
	pin.invalid = true
	pin.element.AddAttributeBool("data-invalid")
	pin.render()
	return pin
}

// Attached joins the cells into one bar.
func (pin *RootComponent) Attached() *RootComponent {
	pin.element.AddAttributeBool("data-attached")
	return pin
}

// Variant sets the cells' look.
func (pin *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(pin.element, ui.KeyVariant, string(variant))
	return pin
}

// Size sets the cells' size.
func (pin *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(pin.element, ui.KeySize, string(size))
	return pin
}

// Palette sets the colour of the cells' focus ring.
func (pin *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(pin.element, palette)
	return pin
}

// Element returns the pin input's element.
func (pin *RootComponent) Element() *element.HtmlElement { return pin.element }

// Component returns the pin input for utility styles.
func (pin *RootComponent) Component() *components.Comp { return &components.Comp{El: pin.element} }
