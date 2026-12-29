// Package toolbar renders Toolbar (Open UI's toolbar proposal): a row of
// controls that is a single Tab stop, with the arrow keys, Home and End
// moving between its controls through the shared roving-focus behaviour.
//
//	Toolbar(
//		ToolbarButton(Text("Bold")),
//		ToolbarButton(Text("Italic")),
//		ToolbarSeparator(),
//		ToolbarLink("/help", Text("Help")),
//	).Label("Formatting")
package toolbar

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
