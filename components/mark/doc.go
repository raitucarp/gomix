// Package mark highlights text for its relevance, such as a search match:
// Chakra UI's Mark.
//
// It is the native mark element, tinted with a palette, yellow unless
// Palette chooses another.
//
//	StyledText(Text("Pages are "), Mark(Text("rendered on the server")), Text("."))
package mark

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
