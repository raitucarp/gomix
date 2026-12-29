// Package kbd renders a key or a key combination the reader presses:
// Chakra UI's Kbd.
//
// A key is the native kbd element. A group nests keys inside one kbd
// element, the HTML way of writing a combination, with a separator between
// them.
//
//	KbdGroup(Kbd(Text("Ctrl")), Kbd(Text("K"))).VariantOutline()
package kbd

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
