// Package drawer renders a panel that slides in from an edge of the
// viewport over the page, also known as a sheet or side panel.
//
// A drawer is a modal dialog element placed on an edge. Like Dialog, its
// trigger opens it with an invoker command, the browser traps focus inside
// and returns it to the trigger, and Escape or a click on the backdrop
// closes it.
//
//	Drawer("filters",
//		DrawerTrigger(Text("Filters")),
//		DrawerBackdrop(),
//		DrawerContent(
//			DrawerHeader(DrawerTitle(Text("Filters"))),
//			DrawerBody(Text("Narrow the results.")),
//			DrawerCloseTrigger(),
//		),
//	).PlacementStart().SizeSmall()
package drawer

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/internal/messages -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
