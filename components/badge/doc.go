// Package badge renders a short label that highlights a status or a
// category: Chakra UI's Badge and Open UI's Badge.
//
// A badge is a span, so it sits inline in text, in table cells and next to
// headings. It takes any content, such as text or an icon followed by text.
//
//	Badge(Text("New")).VariantSolid().PaletteGreen()
//	Badge(Icon(LuCheck()), Text("Verified")).VariantSurface().SizeMedium()
package badge

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
