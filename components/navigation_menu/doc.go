// Package navigationmenu renders a navigation menu: a site's main links,
// some of them opening a panel of further links. It is Chakra UI's
// Navigation Menu and Open UI's navigation bar.
//
// It is a navigation landmark, not an ARIA menu. Each panel is a popover
// opened by its trigger, so panels open on click, close on Escape or a
// click elsewhere, and only one is open at a time, all without script.
// The browser behaviour adds opening on hover after a short delay, the
// arrow keys between the top-level entries and inside a panel, and
// ArrowDown to open a panel. With Viewport the panels share one box that
// resizes smoothly as the reader moves between them.
//
//	NavigationMenu(
//		NavigationMenuItem("products",
//			NavigationMenuTrigger(Text("Products")),
//			NavigationMenuContent(
//				NavigationMenuLink("/analytics", Text("Analytics")),
//				NavigationMenuLink("/automation", Text("Automation")),
//			),
//		),
//		NavigationMenuItem("pricing", NavigationMenuLink("/pricing", Text("Pricing"))),
//	)
package navigationmenu

//gomix:alias NavigationMenu

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
