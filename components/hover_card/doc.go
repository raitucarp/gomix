// Package hover_card renders a card of extra detail that appears while
// the pointer rests on a link: Chakra UI's HoverCard, the rich hint of
// Open UI's interest invokers. Use it for previews a sighted pointer user
// may want, never for anything essential.
//
// The trigger is a link with interestfor pointing at the card, a hint
// popover, so browsers with interest invokers show and hide it with no
// script; elsewhere the shared interest behaviour does, after the same
// delays. CSS anchor positioning places it.
//
//	HoverCard("profile-card",
//		HoverCardTrigger("/people/ada", Text("@ada")),
//		HoverCardContent(
//			HoverCardArrow(),
//			Text("Ada Lovelace wrote the first published program."),
//		),
//	).OpenDelay(600 * time.Millisecond)
package hover_card

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/popover -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
