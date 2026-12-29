// Package em renders stressed emphasis within text: Chakra UI's Em.
//
// It is the native em element, which changes how a sentence is read
// aloud; for text that only looks different, style a span instead.
//
//	StyledText(Text("Recipes are compiled "), Em(Text("once")), Text(" per page."))
package em

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
