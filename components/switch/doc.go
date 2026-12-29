// Package switchcontrol renders an on and off control that takes effect at
// once: Chakra UI's Switch and Open UI's switch. The package is named
// switchcontrol because switch is a Go keyword; its aliases are Switch.
//
// It is a native checkbox input with the switch role, inside its label and
// drawn as a track with a sliding thumb. It submits its name and value
// while on, toggles with Space and needs no script.
//
//	Switch(Text("Email notifications")).Name("notifications").Checked().PaletteGreen()
//
//gomix:alias Switch
package switchcontrol

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
