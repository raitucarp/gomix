package formatbyte

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"strconv"
)

// RootComponent is a size written for a locale.
type RootComponent struct {
	element               *element.HtmlElement
	value                 float64
	locale                Locale
	unit                  Unit
	unitSystem            UnitSystem
	unitDisplay           UnitDisplay
	maximumFractionDigits int
	refresh               refresh
}

// Root renders value, a count of bytes, as text in a data element whose
// value attribute keeps the count, written for the language of the page
// it is rendered in.
func Root(value float64) *RootComponent {
	element := element.Data(element.Text("")).Element()
	recipe.Part(element, ui.RootPart)
	element.AddAttribute("value", strconv.FormatFloat(value, 'f', -1, 64))
	return &RootComponent{
		element: element, value: value,
		unit: UnitByte, unitSystem: UnitSystemDecimal, unitDisplay: UnitDisplayShort,
		maximumFractionDigits: 2,
	}
}

// Locale formats the size for locale. Without one, the size is written
// for the language of the page it is rendered in.
func (size *RootComponent) Locale(locale Locale) *RootComponent {
	size.locale = locale
	return size
}

// Unit sets what the value counts. Bytes are the default.
func (size *RootComponent) Unit(unit Unit) *RootComponent {
	size.unit = unit
	return size
}

// UnitSystem sets the base the size is scaled by. Decimal is the
// default.
func (size *RootComponent) UnitSystem(system UnitSystem) *RootComponent {
	size.unitSystem = system
	return size
}

// UnitDisplay sets how the unit is written.
func (size *RootComponent) UnitDisplay(display UnitDisplay) *RootComponent {
	size.unitDisplay = display
	return size
}

// MaximumFractionDigits rounds the scaled size to at most digits
// fraction digits; the default is two.
func (size *RootComponent) MaximumFractionDigits(digits int) *RootComponent {
	size.maximumFractionDigits = digits
	return size
}

// Tabular gives every digit the same width, so sizes line up in columns.
func (size *RootComponent) Tabular() *RootComponent {
	recipe.Set(size.element, keyTabular, "true")
	return size
}

// String returns the formatted size.
func (size *RootComponent) String() string {
	return size.written().text()
}

// Element returns the size's element, its text formatted.
func (size *RootComponent) Element() *element.HtmlElement {
	written := size.written()
	size.element.GetNode().FirstChild.Data = written.text()
	size.followLanguage(written)
	return size.element
}

// Component returns the size for utility styles.
func (size *RootComponent) Component() *components.Comp { return &components.Comp{El: size.Element()} }
