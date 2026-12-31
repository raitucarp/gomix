// Package pin_input renders a row of one-character cells for a code, such
// as a one-time password or a PIN.
//
// Typing moves to the next cell, Backspace to the previous one, and pasting
// or autofilling a code spreads it over the cells. The form receives the
// whole code under the field's name. Without JavaScript each cell submits
// its character under that name, in order, so a server that joins the
// values of the name reads the code either way.
//
//	PinInput().Name("code").Length(6).OneTimeCode().Label("Verification code")
//	PinInput().Name("pin").Mask().Attached()
package pin_input

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/internal/messages -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
