// Package native_select styles the browser's own select element: Chakra
// UI's NativeSelect.
//
// The select keeps everything the platform gives it, the system picker on
// phones, typeahead and form submission, and gets the look of the other
// form controls with a chevron indicator.
//
//	NativeSelect(
//		NativeSelectOption("nl", Text("Netherlands")),
//		NativeSelectOption("id", Text("Indonesia")),
//	).Name("country").Placeholder("Choose a country").DefaultValue("id")
package native_select

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
