// Package code renders a piece of code within text: Chakra UI's Code.
//
// It is the native code element, drawn as a small chip in the palette's
// colours. Inside a pre element it draws nothing of its own, so the same
// component also serves as the code of a preformatted block.
//
//	StyledText(Text("Run "), Code(Text("go generate")), Text(" after editing."))
package code

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
