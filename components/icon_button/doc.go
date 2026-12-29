// Package icon_button renders a button that shows only an icon: Chakra
// UI's IconButton and Open UI's icon-only button.
//
// It is a square Button. Since nothing visible names it, the label is
// required: it becomes the button's aria-label.
//
//	IconButton("Search orders", RenderGlyph(GlyphSearch)).VariantOutline().SizeSmall()
package icon_button

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/button -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
