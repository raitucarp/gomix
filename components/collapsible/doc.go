// Package collapsible renders a heading that shows or hides one section of
// content: Chakra UI's Collapsible and Open UI's disclosure.
//
// The collapsible is a native details element, so it opens and closes
// without any script and its content is found by the browser's find in
// page. Where the browser supports the details-content pseudo-element and
// interpolate-size, the section slides open and closed; elsewhere it
// appears at once.
//
//	Collapsible(
//		CollapsibleTrigger(Text("Show the full changelog"), CollapsibleIndicator()),
//		CollapsibleContent(Text("Version 2.1 adds dark mode.")),
//	).DefaultOpen()
package collapsible

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
