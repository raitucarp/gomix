// Package radio_card renders a set of options as cards of which the user
// picks one: Chakra UI's RadioCard, the card variant of Open UI's radio
// button.
//
// Each card is the label of a native radio input and the group gives them
// one name, so the browser keeps one selected, moves between them with the
// arrow keys and submits the chosen value with the form, without script.
//
//	RadioCardGroup(
//		RadioCard(RadioCardLabel(Text("Monthly")), RadioCardDescription(Text("$12 a month"))).Value("monthly"),
//		RadioCard(RadioCardLabel(Text("Yearly")), RadioCardDescription(Text("$120 a year"))).Value("yearly"),
//	).Name("plan").DefaultValue("yearly").PaletteBlue()
package radio_card

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
