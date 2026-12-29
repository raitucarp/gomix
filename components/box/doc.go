// Package box renders Box, the plainest layout component: an element that
// holds children and takes utility styles. Chakra UI builds every other
// component on it; in gomix it is the element to reach for when no other
// layout component fits.
//
//	Box(
//		Text("Two bedrooms, one bathroom"),
//	).AsSection().Style(Px(4), Py(3), Border(), RoundedLg())
package box

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
