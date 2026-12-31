// Package tour renders a guided tour: a series of steps, each pointing at
// a part of the page with a short explanation.
//
// Each step is a dialog in a popover, placed next to its target, the
// element its CSS selector finds, while a spotlight dims the rest of the
// page. The reader moves on with Next and Back or the arrow keys, and
// leaves with Skip or Escape; focus returns where it was. With StorageKey
// the reader's progress is kept in the browser, so a finished tour does
// not start again and an interrupted one resumes.
//
//	onboarding := Tour(
//		TourStep("#search", TourTitle(Text("Search")), TourDescription(Text("Find any page."))),
//		TourStep("#account", TourTitle(Text("Your account")), TourDescription(Text("Settings live here."))).PlacementLeft(),
//	).StorageKey("onboarding")
//	Div(TourTrigger(onboarding, Text("Take the tour")), onboarding)
package tour

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/internal/messages -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
