//gomix:alias Design

// Package design describes a whole design system in Go: colour scales
// made from one colour, fonts and text styles, spacing, radii, shadows and
// other theme settings, the roles colours play (surface, ink, edge) in
// light and dark mode, modes such as high contrast or compact, and the
// look of each component.
//
//	var Harbour = design.System("Harbour",
//		design.ColorScale("brand", "#0e7490"),
//		design.TextStyle("heading", value.Rem(2.5), design.Weight(700), design.LineHeight(1.1)),
//		design.Role(ui.TokenSurface, design.FromScale("brand", 25)),
//		design.DefaultPalette("brand"),
//		design.Mode("compact", design.Settings(theme.SpacingVar(value.Rem(0.2)))),
//		design.Component("button", ui.RecipeDefault(ui.KeySize, "lg")),
//	)
//
// UseDesignSystem applies a design system to a whole app; Apply applies it
// to one element and what it holds. A design system reads and writes the
// W3C Design Tokens format: Tokens and TokensFile read a token file or a
// resolver document, and the Tokens and Resolver methods write them, so
// designers' tools and Go code can share one source.
package design
