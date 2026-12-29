// Package themescope applies a colour palette, a colour scheme or both to
// part of a page: Chakra UI's Theme, which forces a subtree into light or
// dark mode.
//
// Inside a dark scope the semantic tokens (TokenBg, TokenFg, ...) and
// every palette take their dark values whatever the reader's preference,
// and native controls draw dark; a light scope does the opposite. Scopes
// nest, the innermost winning. A palette makes the palette tokens of the
// whole subtree follow it, as Palette does on any component.
//
//	ThemeScope(
//		Heading(Text("Night mode preview")),
//		Button(Text("Save")),
//	).ColorSchemeDark().PaletteTeal()
package themescope

//gomix:alias ThemeScope

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
