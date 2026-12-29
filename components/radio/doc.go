// Package radio renders a set of options of which the user picks one:
// Chakra UI's RadioGroup and Open UI's radio button.
//
// Each radio is a native radio input inside its label, drawn over by a
// styled circle, and the group gives them one name. The browser keeps one
// selected, moves between them with the arrow keys and submits the chosen
// value with the form; no script is needed.
//
//	RadioGroup(
//		Radio(Text("Standard, free")).Value("standard"),
//		Radio(Text("Express, $9")).Value("express"),
//	).Name("shipping").DefaultValue("standard").PaletteBlue()
package radio

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
