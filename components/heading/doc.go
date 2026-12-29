// Package heading renders a section heading: Chakra UI's Heading.
//
// A heading is an h2 unless As picks another level, so the document
// outline stays correct whatever size the heading is drawn at.
//
//	Heading(Text("Pricing")).AsLevel1().Size4xl()
package heading

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
