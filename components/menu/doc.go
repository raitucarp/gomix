// Package menu renders a list of actions or options that opens from a
// button: Chakra UI's Menu and Open UI's menu elements, following the
// WAI-ARIA menu button pattern.
//
// The list is a native popover opened by its trigger through
// popovertarget, so it closes on Escape or a click outside and returns
// focus to the trigger. Its items form a focus group: the arrow keys,
// Home, End and typing move between them. Checkbox and radio items keep
// the menu open and track their checked state; submenus open to the side
// with the right arrow key, by hovering or by clicking. CSS anchor
// positioning places each list.
//
//	Menu("file",
//		MenuTrigger(Text("File")),
//		MenuContent(
//			MenuItem("new", Text("New file"), MenuItemCommand("Ctrl N")),
//			MenuItem("open", Text("Open")),
//			MenuSeparator(),
//			MenuCheckboxItem("autosave", Text("Save automatically")).Checked(),
//		),
//	)
package menu

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
