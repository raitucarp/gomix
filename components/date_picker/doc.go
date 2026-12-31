//gomix:alias DatePicker

// Package datepicker renders a field to type or pick a date, or a range
// of dates: segmented date inputs with a button opening a calendar in a
// popover, as in Open UI's date picker and the WAI-ARIA date picker
// dialog.
//
// Typing a full date shows it in the calendar; picking a day, or a
// preset, fills the inputs and closes the popover, which also closes when
// the user clicks outside it or presses Escape. Forms submit the date
// (2026-03-05), or the range as an ISO 8601 interval
// (2026-03-05/2026-03-09), named after the picker.
//
//	DatePicker("stay").Label("Stay").Range().
//		Min(time.Now()).
//		Presets(
//			DatePickerPreset{Label: "This weekend", Start: saturday, End: sunday},
//		)
package datepicker

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/calendar,components/date_input,components/internal/messages -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
