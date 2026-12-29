// Package separator renders Separator (Chakra UI's Separator, also known
// as Divider): a line between pieces of content, horizontal or vertical,
// solid, dashed or dotted, optionally with a label in the middle.
//
// A plain separator is an hr, so it is announced as a separator.
//
//	Separator().VariantDashed()
//	Separator().Label(Text("or"))
package separator

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
