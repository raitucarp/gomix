// Package steps renders steps: the stages of a multi-step process, such
// as a checkout, and how far the reader has come. It is Chakra UI's Steps.
//
// The current step is rendered on the server, so a process kept on the
// server needs no script: each step shows whether it is complete, current
// or still to come. Add a Content for each step and the previous and next
// triggers, and the browser behaviour moves through the steps in place.
//
//	Steps(
//		StepsList(
//			StepsItem(StepsTitle(Text("Contact")), StepsDescription(Text("Email and phone"))),
//			StepsItem(StepsTitle(Text("Shipping")), StepsDescription(Text("Address"))),
//			StepsItem(StepsTitle(Text("Payment")), StepsDescription(Text("Card details"))),
//		),
//	).DefaultStep(1)
package steps

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
