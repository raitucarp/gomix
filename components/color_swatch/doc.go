// Package color_swatch renders a chip that previews a colour: Chakra UI's
// ColorSwatch.
//
// The colour is painted over a checkerboard, so a translucent colour shows
// its transparency. The chip is announced as an image named after the
// colour; give it a Label when the colour value means little to a reader.
//
//	ColorSwatch("#3b82f6").SizeLarge().ShapeCircle()
//	ColorSwatch("rgb(59 130 246 / 50%)").Label("Sky, half transparent")
package color_swatch

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
