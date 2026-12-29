// Package icon renders an SVG icon at a size and in a colour: Chakra UI's
// Icon and Open UI's Icon.
//
// Root takes an icon from any gomix icon module (an icons.IsIcon, such as
// LuHouse from icons/lucide or FaHouse from icons/fontawesome-6) or any
// other component that renders an svg element; Glyph takes one of the
// glyphs components draw. Icons are decorative by default, hidden from
// assistive technology; Label makes one meaningful.
//
//	Icon(LuHouse()).SizeLarge().ColorMuted()
//	Icon(LuTriangleAlert()).PaletteOrange().Label("Warning")
//	IconGlyph(GlyphSpinner).Spin()
package icon

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
