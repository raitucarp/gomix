package statistic

import "github.com/raitucarp/gomix/element"

// ValueComponent is a statistic's value written from a number.
type ValueComponent struct {
	element *element.HtmlElement
	number  float64
	format  numberFormat
	unit    string
}

// Value renders number as a statistic's value, written as a plain number with
// thousands separated (93,540.5) unless an option sets another format.
func Value(number float64) *ValueComponent {
	element := element.Div().Element()
	element.ChangeTagName("dd")
	recipe.Part(element, partValueText)
	return &ValueComponent{element: element, number: number, format: numberFormat{decimals: -1}}
}

// Currency writes the number as an amount in the currency with the given
// ISO 4217 code, such as "USD" ($93,540.50) or "EUR" (€93,540.50).
func (value *ValueComponent) Currency(code string) *ValueComponent {
	value.format.currency = code
	return value
}

// Percent writes the number, a fraction, as a percentage: 0.12 is 12%.
func (value *ValueComponent) Percent() *ValueComponent {
	value.format.percent = true
	return value
}

// Compact writes large numbers short: 1,200 is 1.2K and 3,400,000 is
// 3.4M.
func (value *ValueComponent) Compact() *ValueComponent {
	value.format.compact = true
	return value
}

// Decimals writes exactly count digits after the decimal point.
func (value *ValueComponent) Decimals(count int) *ValueComponent {
	value.format.decimals = max(count, 0)
	return value
}

// Unit writes a unit after the number, such as "ms" or "kg".
func (value *ValueComponent) Unit(unit string) *ValueComponent {
	value.unit = unit
	return value
}

// Text returns the value as written.
func (value *ValueComponent) Text() string {
	return value.format.format(value.number)
}

// Element returns the value's element, written with the current options.
func (value *ValueComponent) Element() *element.HtmlElement {
	node := value.element.GetNode()
	for node.FirstChild != nil {
		node.RemoveChild(node.FirstChild)
	}
	value.element.Children(element.Text(value.Text()))
	if value.unit != "" {
		value.element.Children(ValueUnit(element.Text(value.unit)).element)
	}
	return value.element
}
