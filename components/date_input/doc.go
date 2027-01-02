//gomix:alias DateInput

// Package dateinput renders a field to type a date into: the browser's
// own date input, or day, month and year segments, as in Open UI's date
// fields and React Aria's DateField.
//
// The native input brings the platform's picker, validation and
// localisation. Of its words, gomix writes only the label and the
// accessible name, which LabelTranslation and AccessibleNameTranslation
// say in the page's language. The rest belongs to the browser and follows
// the reader's browser or system language, whatever the page's: the order
// and placeholder of the date it shows (mm/dd/yyyy, TT.MM.JJJJ), its
// calendar popup and its validation messages. Neither the lang attribute
// nor a placeholder attribute changes them, so gomix sets neither.
//
// Segmented, gomix writes every word itself, so the whole field follows
// the page's language: one spin button per part, in the order that
// language writes a date unless the app chooses one, with its separators
// and placeholders: mm/dd/yyyy in American English, TT.MM.JJJJ in German,
// éééé. hh. nn. in Hungarian, 年/月/日 in Japanese. The arrow keys step a
// segment, digits type it and move on, Backspace empties it. Either way,
// forms submit an ISO 8601 date (2026-03-05) named after the field.
//
//	DateInput("birthday").Label("Birthday").Segmented().OrderDayMonthYear()
package dateinput

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
