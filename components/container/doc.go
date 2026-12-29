// Package container renders Container: a centred column of content whose
// width is capped at a size preset, with padding at the sides that grows
// with the screen. Fluid containers fill the width.
//
//	Container(
//		Heading(Text("Release notes")),
//	).SizeMedium()
package container

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
