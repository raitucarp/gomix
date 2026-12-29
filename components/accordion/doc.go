// Package accordion renders a stack of headings that each show or hide a
// section of content: Chakra UI's Accordion and Open UI's exclusive
// accordion.
//
// Items are native details elements. The items of an exclusive accordion
// share a name, so the browser keeps one open without any script; arrow
// keys, Home and End move between the headings through the shared
// roving-focus behaviour.
//
//	Accordion(
//		AccordionItem("shipping",
//			AccordionTrigger(Text("Shipping")),
//			AccordionContent(Text("Orders ship within two working days.")),
//		),
//	).VariantEnclosed().SizeMedium().DefaultValue("shipping")
package accordion

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
