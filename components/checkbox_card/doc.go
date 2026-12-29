// Package checkbox_card renders an option as a card the user selects or
// deselects: Chakra UI's CheckboxCard.
//
// The whole card is the label of a native checkbox input, so clicking
// anywhere on it toggles the option, Space toggles it from the keyboard,
// and its name and value submit with a plain HTML form, without script.
//
//	CheckboxCardGroup(
//		CheckboxCard(
//			CheckboxCardLabel(Text("Analytics")),
//			CheckboxCardDescription(Text("Page views and visitors")),
//		).Value("analytics"),
//		CheckboxCard(CheckboxCardLabel(Text("Backups"))).Value("backups"),
//	).Name("addons").PaletteBlue()
package checkbox_card

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
