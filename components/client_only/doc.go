// Package clientonly shows content only once Alpine has started, and a
// fallback until then: Chakra UI's ClientOnly, drawn with Alpine's
// x-cloak.
//
// Use it for content that means nothing without script, such as a
// control that reads the clock or the reader's settings. The fallback is
// what readers see before Alpine starts, and what they keep without
// JavaScript.
//
//	ClientOnly(themeToggle()).Fallback(Skeleton())
package clientonly

//gomix:alias ClientOnly

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,addons/alpinejs -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
