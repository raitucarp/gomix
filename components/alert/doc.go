// Package alert renders a message about a state that affects a page or a
// feature: Chakra UI's Alert and Open UI's alert.
//
// The status chooses the indicator glyph, the colours and the role: errors
// and warnings are announced at once (role alert), other statuses politely
// (role status). A closable alert has a close button that hides it.
//
//	Alert(
//		AlertTitle(Text("Payment failed")),
//		AlertDescription(Text("Your card was declined.")),
//	).StatusError().VariantSurface()
package alert

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/close_button -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
