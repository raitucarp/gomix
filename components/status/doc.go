// Package status renders a coloured dot beside a label that tells the
// state of something, such as a server being online.
//
// The dot is decoration; the label carries the meaning.
//
//	Status(Text("Online")).PaletteGreen()
package status

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
