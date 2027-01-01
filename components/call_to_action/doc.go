// Package call_to_action renders a band that asks the visitor to act,
// usually at the end of a landing page: a title, a line of text and one
// or two buttons, in the palette's colours.
//
//	CallToAction(
//		CallToActionTitle(Text("Ready for a calmer week?")),
//		CallToActionDescription(Text("Start free; no card needed.")),
//		CallToActionActions(Button(Text("Start for free"))),
//	).VariantSolid().PaletteTeal()
package call_to_action

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
