// Package simple_grid renders SimpleGrid: a grid of equal columns, either
// a fixed number of them or as many as fit at a minimum width, so the grid
// adapts to its container without breakpoints.
//
//	SimpleGrid(
//		Text("Plan"), Text("Build"), Text("Ship"),
//	).MinChildWidth(Rem(12)).Gap(4)
package simple_grid

//gomix:alias SimpleGrid

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
