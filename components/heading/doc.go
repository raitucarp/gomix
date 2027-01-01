// Package heading renders a section heading.
//
// A heading is an h2 unless As picks another level, so the document
// outline stays correct whatever size the heading is drawn at.
//
//	Heading(Text("Pricing")).AsLevel1().Size4xl()
package heading

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
