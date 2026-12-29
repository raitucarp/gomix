// Package highlight marks the parts of a text that match a query, such as
// a search term in its results: Chakra UI's Highlight.
//
// The matching happens on the server: the text is split around every match
// and each match becomes a mark element, so the page needs no script.
//
//	Highlight("Server-rendered pages with no build step", "server", "build").
//		IgnoreCase()
package highlight

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
