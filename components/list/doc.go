// Package list renders a list of items, unordered or ordered: Chakra UI's
// List and Open UI's List.
//
// Lists are native ul and ol elements. Marker picks the bullet or
// numbering style; Indicator replaces the markers with an icon, for every
// item or for one, as in a list of features.
//
//	List(
//		ListItem(Text("Server rendering")),
//		ListItem(Text("Static generation")),
//	).IndicatorCheck().PaletteGreen()
package list

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
