// Package number_input renders a field for a number with buttons that step
// it up and down: Chakra UI's NumberInput and Open UI's number input.
//
// The server renders a native number input, which submits, validates its
// range and steps with the arrow keys without JavaScript. Once the page's
// behaviour script runs, the field becomes a spin button that shows the
// value formatted (as currency, a percentage or a unit), steps by
// PageUp/PageDown and jumps to its ends with Home and End; the form still
// receives the plain number.
//
//	NumberInput().Name("quantity").DefaultValue(1).Minimum(1).Maximum(10)
//	NumberInput().Name("price").DefaultValue(19.5).Step(0.5).Currency("EUR")
package number_input

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
