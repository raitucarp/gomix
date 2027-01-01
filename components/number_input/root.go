package number_input

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"strconv"
)

// RootComponent is a number input: the field and its step buttons.
type RootComponent struct {
	element   *element.HtmlElement
	input     *element.HtmlElement
	increment *element.HtmlElement
	decrement *element.HtmlElement
	layout    Layout
	disabled  bool
	options   options
}

// Root renders a number input that steps by 1. Name it, as any field, with
// Name.
func Root() *RootComponent {
	number := &RootComponent{element: element.Div().Element(), layout: Stacked, options: options{Step: 1}}
	recipe.Part(number.element, ui.RootPart)

	number.input = element.Input().Type(element.NumberInputType).Element()
	recipe.Part(number.input, partInput)
	number.input.AddAttribute("step", "1")
	inputBinding.Bind(number.input)

	number.arrange()
	number.attach()
	return number
}

// arrange renders the step buttons for the layout and puts the parts in
// order: the field and a column of buttons at its end, or the minus button,
// the field and the plus button.
func (number *RootComponent) arrange() {
	root := number.element.GetNode()
	for child := root.FirstChild; child != nil; child = root.FirstChild {
		root.RemoveChild(child)
	}
	glyphs := triggerGlyphs[number.layout]
	number.increment = trigger(partIncrement, "Increase", glyphs[0], incrementBinding)
	number.decrement = trigger(partDecrement, "Decrease", glyphs[1], decrementBinding)
	if number.disabled {
		number.increment.AddAttributeBool("disabled")
		number.decrement.AddAttributeBool("disabled")
	}
	if number.layout == Stepper {
		number.element.Children(number.decrement, number.input, number.increment)
		return
	}
	control := element.Div(number.increment, number.decrement).Element()
	recipe.Part(control, partControl)
	number.element.Children(number.input, control)
}

// attach (re)creates the behaviour with the current options.
func (number *RootComponent) attach() {
	numberInputData.Attach(number.element, number.options)
}

// decimal renders a float as the shortest decimal that reads back the same.
func decimal(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

// Name names the field in the submitted form.
func (number *RootComponent) Name(name string) *RootComponent {
	number.input.AddAttribute("name", name)
	return number
}

// Id sets the field's id, so a label can point at it.
func (number *RootComponent) Id(id element.ElementIdentifier) *RootComponent {
	number.input.AddAttribute("id", string(id))
	return number
}

// Placeholder sets the hint shown while the field is empty.
func (number *RootComponent) Placeholder(text string) *RootComponent {
	number.input.AddAttribute("placeholder", text)
	return number
}

// DefaultValue sets the number the field starts with.
func (number *RootComponent) DefaultValue(value float64) *RootComponent {
	number.input.AddAttribute("value", decimal(value))
	return number
}

// Minimum sets the smallest number allowed; Home jumps to it.
func (number *RootComponent) Minimum(minimum float64) *RootComponent {
	number.options.Minimum = &minimum
	number.input.AddAttribute("min", decimal(minimum))
	number.attach()
	return number
}

// Maximum sets the largest number allowed; End jumps to it.
func (number *RootComponent) Maximum(maximum float64) *RootComponent {
	number.options.Maximum = &maximum
	number.input.AddAttribute("max", decimal(maximum))
	number.attach()
	return number
}

// Step sets how much the buttons and arrow keys change the number, and the
// precision it is rounded to.
func (number *RootComponent) Step(step float64) *RootComponent {
	number.options.Step = step
	number.input.AddAttribute("step", decimal(step))
	number.attach()
	return number
}

// LargeStep sets how much PageUp and PageDown change the number; ten steps
// by default.
func (number *RootComponent) LargeStep(step float64) *RootComponent {
	number.options.LargeStep = step
	number.attach()
	return number
}

// Currency shows the number as an amount of a currency, such as "EUR" or
// "USD", while the field is not being edited.
func (number *RootComponent) Currency(code string) *RootComponent {
	return number.withFormat(func(format *format) {
		format.Style, format.Currency, format.Unit = formatCurrency, code, ""
	})
}

// Percent shows the number as a percentage while the field is not being
// edited: 0.25 shows as 25%.
func (number *RootComponent) Percent() *RootComponent {
	return number.withFormat(func(format *format) {
		format.Style, format.Currency, format.Unit = formatPercent, "", ""
	})
}

// Unit shows the number with a unit while the field is not being edited,
// e.g. "kilogram" or "kilometer-per-hour" (Unicode CLDR unit names).
func (number *RootComponent) Unit(unit string) *RootComponent {
	return number.withFormat(func(format *format) {
		format.Style, format.Currency, format.Unit = formatUnit, "", unit
	})
}

// FractionDigits shows at least fewest and at most most digits after the
// decimal separator while the field is not being edited.
func (number *RootComponent) FractionDigits(fewest int, most int) *RootComponent {
	return number.withFormat(func(format *format) {
		format.MinimumFractionDigits, format.MaximumFractionDigits = &fewest, &most
	})
}

// Locale formats the number for a language, such as "de-DE"; the reader's
// language by default.
func (number *RootComponent) Locale(tag string) *RootComponent {
	number.options.Locale = tag
	number.attach()
	return number
}

func (number *RootComponent) withFormat(change func(*format)) *RootComponent {
	if number.options.Format == nil {
		number.options.Format = &format{}
	}
	change(number.options.Format)
	number.attach()
	return number
}

// Required makes the field required.
func (number *RootComponent) Required() *RootComponent {
	number.input.AddAttributeBool("required")
	return number
}

// Disabled disables the field and its buttons.
func (number *RootComponent) Disabled() *RootComponent {
	number.input.AddAttributeBool("disabled")
	number.disabled = true
	number.arrange()
	number.element.AddAttributeBool("data-disabled")
	return number
}

// ReadOnly lets the number be read and copied but not changed.
func (number *RootComponent) ReadOnly() *RootComponent {
	number.input.AddAttributeBool("readonly")
	return number
}

// Invalid marks the field as failing validation.
func (number *RootComponent) Invalid() *RootComponent {
	number.input.Aria("invalid", "true")
	number.input.AddAttributeBool("data-invalid")
	number.element.AddAttributeBool("data-invalid")
	return number
}

// Layout sets where the step buttons sit: Stacked inside the field's end,
// or Stepper on either side of it.
func (number *RootComponent) Layout(layout Layout) *RootComponent {
	if _, known := triggerGlyphs[layout]; !known {
		layout = Stacked
	}
	recipe.Set(number.element, keyLayout, string(layout))
	number.layout = layout
	number.arrange()
	return number
}

// Variant sets the field's look.
func (number *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(number.element, ui.KeyVariant, string(variant))
	return number
}

// Size sets the field's size.
func (number *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(number.element, ui.KeySize, string(size))
	return number
}

// Palette sets the colour of the field's focus ring.
func (number *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(number.element, palette)
	return number
}

// Element returns the number input's element.
func (number *RootComponent) Element() *element.HtmlElement { return number.element }

// Component returns the number input for utility styles.
func (number *RootComponent) Component() *components.Comp {
	return &components.Comp{El: number.element}
}
