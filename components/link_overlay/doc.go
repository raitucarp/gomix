// Package link_overlay makes a whole card clickable through one real link:
// Chakra UI's LinkBox and LinkOverlay, and Open UI's link area delegation.
//
// The overlay is an ordinary anchor inside the card, usually around its
// heading. A pseudo-element stretches it over the box, so a click anywhere
// on the card follows the link, while other links and buttons inside the
// box stay above it and keep working. Screen readers and the keyboard meet
// a single link with a meaningful name, not a card-sized one.
//
//	LinkOverlayBox(
//		Heading(LinkOverlay(Text("Release notes")).Href("/blog/release")),
//		StyledText(Text("Everything new in this version.")),
//	)
package link_overlay

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
