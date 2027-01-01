// Package mark highlights text for its relevance, such as a search match.
//
// It is the native mark element, tinted with a palette, yellow unless
// Palette chooses another.
//
//	StyledText(Text("Pages are "), Mark(Text("rendered on the server")), Text("."))
package mark

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
