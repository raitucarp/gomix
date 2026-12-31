// Package rating renders a row of stars to give or show a score.
//
// Each star is a native radio button, so the rating submits, takes the
// arrow keys and needs no JavaScript; CSS fills the stars up to the chosen
// one and previews the score under the pointer. With AllowHalf every star
// is split into two halves, each a radio of its own.
//
//	Rating().Name("score").DefaultValue(4).Label("Rate this recipe")
//	Rating().DefaultValue(3.5).AllowHalf().ReadOnly()
package rating

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/internal/messages -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
