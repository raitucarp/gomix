// Package icon_button renders a button that shows only an icon: Open
// UI's icon-only button.
//
// It is a square Button. Since nothing visible names it, the label is
// required: it becomes the button's aria-label.
//
//	IconButton("Search orders", RenderGlyph(GlyphSearch)).VariantOutline().SizeSmall()
package icon_button

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
