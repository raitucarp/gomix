// Package indicator renders Indicator: an element pinned to a corner or an edge
// of its nearest positioned ancestor and centred on it, such as a count
// on an icon or a status dot on an avatar. The parent needs Relative().
//
//	Box(
//		Avatar(...),
//		Indicator(Badge(Text("3"))).PlacementBottomEnd(),
//	).Style(Relative(), InlineBlock())
package indicator

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
