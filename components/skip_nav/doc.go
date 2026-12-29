// Package skipnav lets keyboard users jump past repeated navigation to the
// main content: Chakra UI's SkipNavLink and SkipNavContent, the bypass
// block of WCAG 2.4.1.
//
// The link is the first focusable element of the page and stays hidden
// until it has focus; the content is the place it moves focus to.
//
//	Body(
//		SkipNav(),
//		siteHeader(),
//		SkipNavContent(Main(article())),
//	)
//
// One page can hold several pairs: give each its own target with
// Target and Id.
package skipnav

//gomix:alias SkipNav

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
