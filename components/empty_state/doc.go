// Package empty_state renders what a page or a list shows when it has
// nothing to show yet: Chakra UI's EmptyState.
//
// It stacks an indicator icon, a title, a description and actions in the
// middle of the space it fills.
//
//	EmptyState(
//		EmptyStateIndicator(RenderGlyph(GlyphSearch)),
//		EmptyStateTitle(Text("No results")),
//		EmptyStateDescription(Text("Try another search.")),
//		EmptyStateActions(Button(Text("Clear filters"))),
//	).SizeLarge()
package empty_state

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
