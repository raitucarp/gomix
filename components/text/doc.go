// Package text renders a run of text with a size, a weight and a tone:
// Chakra UI's Text and Open UI's Text.
//
// The component is aliased as StyledText, because Text is the text node
// that every component takes as a child. It renders a paragraph unless As
// picks another element, and inherits its size, weight and colour from the
// surrounding text until an option sets them.
//
//	StyledText(Text("Orders ship within two working days.")).
//		SizeSmall().WeightMedium().ToneMuted()
package text

//gomix:alias StyledText

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
