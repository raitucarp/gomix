// Package command renders a command palette: a search input over a list of
// commands, in groups, narrowed by every word the user types. It follows
// cmdk's command menu and the WAI-ARIA combobox pattern with a list that
// is always shown.
//
// Focus stays in the input. The arrow keys move the highlight, announced
// with aria-activedescendant, Enter runs the highlighted command and
// Escape empties the input. A command follows its link, when it has one,
// and dispatches a gomix-command event with its value. Modal puts the
// palette in a dialog element, which ModalTrigger and a keyboard shortcut
// open.
//
//	palette := Command("actions",
//		CommandItemGroup("Pages",
//			CommandItem("home", "Home").Href("/"),
//			CommandItem("settings", "Settings").Href("/settings").Shortcut("Ctrl", ","),
//		),
//		CommandItemGroup("Theme",
//			CommandItem("dark", "Use dark theme").Keywords("night"),
//		),
//	).Placeholder("Type a command or search")
//	modal := CommandModal(palette).Hotkey("k")
//	Div(CommandModalTrigger(modal, Text("Search")), modal)
package command

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/internal/messages -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
