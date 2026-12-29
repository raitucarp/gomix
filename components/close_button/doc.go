// Package close_button renders the button that closes something, such as
// a dialog, an alert or a toast: Chakra UI's CloseButton and Open UI's
// close button.
//
// It is an IconButton drawing the close glyph, labelled "Close" and ghost
// by default. As an invoker it closes a dialog without any script.
//
//	CloseButton().CommandFor("settings").CommandClose()
package close_button

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/icon_button -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
