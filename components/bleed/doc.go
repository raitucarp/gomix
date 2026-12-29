// Package bleed renders Bleed: content that breaks out of its container's
// padding with negative margins, such as an image running to the edges of
// a card or an article.
//
//	Box(
//		Bleed(Img().Src("/cover.jpg").Alt("Book cover")).Inline(6),
//		Text("A field guide to coastal birds"),
//	).Style(Px(6), Border(), RoundedLg())
package bleed

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
