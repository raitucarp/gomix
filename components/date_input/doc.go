//gomix:alias DateInput

// Package dateinput renders a field to type a date into: the browser's
// own date input, or day, month and year segments, as in Open UI's date
// fields and React Aria's DateField.
//
// The native input brings the platform's picker, validation and
// localisation, which follow the reader's browser rather than the page's
// language. Segmented shows one spin button per part, in the order the
// page's language writes a date unless the app chooses one, with that
// language's separator and placeholders: mm/dd/yyyy in American English,
// TT.MM.JJJJ in German, 年/月/日 in Japanese. The arrow keys step a
// segment, digits type it and move on, Backspace empties it. Either way, forms submit an ISO 8601 date
// (2026-03-05) named after the field.
//
//	DateInput("birthday").Label("Birthday").Segmented().OrderDayMonthYear()
package dateinput

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
