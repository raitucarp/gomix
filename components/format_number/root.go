package formatnumber

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"strconv"
)

// RootComponent is a number written for a locale.
type RootComponent struct {
	element *element.HtmlElement
	value   float64
	locale  Locale
	options options
	refresh refresh
}

// Root renders value as text in a data element whose value attribute
// keeps the number itself, written for the language of the page it is
// rendered in.
func Root(value float64) *RootComponent {
	element := element.Data(element.Text("")).Element()
	recipe.Part(element, ui.RootPart)
	element.AddAttribute("value", strconv.FormatFloat(value, 'f', -1, 64))
	return &RootComponent{element: element, value: value}
}

// Locale formats the number for locale. Without one, the number is
// written for the language of the page it is rendered in.
func (number *RootComponent) Locale(locale Locale) *RootComponent {
	number.locale = locale
	return number
}

// Percent writes the number as a percentage: 0.25 is 25%.
func (number *RootComponent) Percent() *RootComponent {
	number.options.Style = stylePercent
	return number
}

// Currency writes the number as an amount of currency, with the
// currency's own fraction digits.
func (number *RootComponent) Currency(currency Currency) *RootComponent {
	number.options.Style = styleCurrency
	number.options.Currency = currency
	return number
}

// CurrencyDisplay chooses how the currency is shown.
func (number *RootComponent) CurrencyDisplay(display CurrencyDisplay) *RootComponent {
	number.options.CurrencyDisplay = display
	return number
}

// Unit writes the number as a measure of unit.
func (number *RootComponent) Unit(unit Unit) *RootComponent {
	number.options.Style = styleUnit
	number.options.Unit = unit
	return number
}

// UnitDisplay chooses how the unit is written.
func (number *RootComponent) UnitDisplay(display UnitDisplay) *RootComponent {
	number.options.UnitDisplay = display
	return number
}

// Notation chooses how the number is written.
func (number *RootComponent) Notation(notation Notation) *RootComponent {
	number.options.Notation = notation
	return number
}

// CompactDisplay chooses the short or long words of compact notation.
func (number *RootComponent) CompactDisplay(display CompactDisplay) *RootComponent {
	number.options.CompactDisplay = display
	return number
}

// SignDisplay chooses when the number shows its sign.
func (number *RootComponent) SignDisplay(display SignDisplay) *RootComponent {
	number.options.SignDisplay = display
	return number
}

// MinimumFractionDigits pads the number with zeros to at least digits
// fraction digits.
func (number *RootComponent) MinimumFractionDigits(digits int) *RootComponent {
	number.options.MinimumFractionDigits = &digits
	return number
}

// MaximumFractionDigits rounds the number to at most digits fraction
// digits.
func (number *RootComponent) MaximumFractionDigits(digits int) *RootComponent {
	number.options.MaximumFractionDigits = &digits
	return number
}

// NoGrouping writes the integer digits without group separators.
func (number *RootComponent) NoGrouping() *RootComponent {
	grouping := false
	number.options.UseGrouping = &grouping
	return number
}

// Tabular gives every digit the same width, so numbers line up in
// columns.
func (number *RootComponent) Tabular() *RootComponent {
	recipe.Set(number.element, keyTabular, "true")
	return number
}

// String returns the formatted number.
func (number *RootComponent) String() string {
	return format(number.value, resolve(number.locale), number.options)
}

// Element returns the number's element, its text formatted.
func (number *RootComponent) Element() *element.HtmlElement {
	number.element.GetNode().FirstChild.Data = number.String()
	number.followLanguage()
	return number.element
}

// Component returns the number for utility styles.
func (number *RootComponent) Component() *components.Comp {
	return &components.Comp{El: number.Element()}
}
