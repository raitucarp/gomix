// Package carousel renders a carousel: a row of slides the reader moves
// through one at a time. It is Open UI's carousel, following the
// WAI-ARIA carousel pattern.
//
// The slides sit in a CSS scroll-snap container, so they can be swiped,
// scrolled and moved with the arrow keys without any script. The browser
// behaviour adds the previous and next buttons, the indicators, looping
// and autoplay, which pauses while the pointer or focus is on the
// carousel and has its own pause button.
//
//	Carousel(
//		CarouselItem(Img().Src("/one.jpg").Alt("Harbour at dawn")),
//		CarouselItem(Img().Src("/two.jpg").Alt("Market street")),
//	).Label("Holiday photos").Loop().Autoplay(5 * time.Second)
package carousel

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/internal/messages -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
