//gomix:alias DateInput

// Package dateinput renders a field to type a date into: the browser's
// own date input, or day, month and year segments, as in Open UI's date
// fields and React Aria's DateField.
//
// The native input brings the platform's picker, validation and
// localisation. Segmented shows one spin button per part in the order the
// app chooses: the arrow keys step a segment, digits type it and move on,
// Backspace empties it. Either way, forms submit an ISO 8601 date
// (2026-03-05) named after the field.
//
//	DateInput("birthday").Label("Birthday").Segmented().OrderDayMonthYear()
package dateinput

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/internal/messages -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
