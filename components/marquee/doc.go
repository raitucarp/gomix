// Package marquee renders content that scrolls past continuously, such as
// a row of logos or a news ticker: Chakra UI's Marquee.
//
// The content is rendered twice on the server, the copy hidden from
// assistive technology, and a CSS animation moves the track by one copy
// per loop, so the scrolling has no seam and needs no script. It pauses
// while the pointer is over it or focus is inside it, and it does not move
// for readers who prefer reduced motion: they can scroll it instead.
//
//	Marquee(Text("Acme"), Text("Globex"), Text("Initech")).
//		Label("Our customers").Duration(30 * time.Second).Edges()
package marquee

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
