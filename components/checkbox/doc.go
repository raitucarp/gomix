// Package checkbox renders a box the user ticks to choose an option:
// Chakra UI's Checkbox and CheckboxGroup, and Open UI's checkbox.
//
// Each checkbox is a native checkbox input inside its label, drawn over by
// a styled box with a check glyph, so it submits its name and value with a
// plain HTML form, toggles with Space and needs no script. A group shares
// one name between its checkboxes and lays them out in a row or column.
// Indeterminate and read-only states are set by a small shared script and
// degrade to plain checkboxes without it.
//
//	CheckboxGroup(
//		Checkbox(Text("Email")).Value("email"),
//		Checkbox(Text("Text message")).Value("sms"),
//	).Name("notify").DefaultValue("email").PaletteBlue()
package checkbox

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
