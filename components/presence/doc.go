// Package presence animates content in and out as Alpine state changes:
// Chakra UI's Presence, drawn with Alpine's x-show and x-transition.
//
// The content enters with a preset animation (fade, scale or a slide from
// any side) when the state becomes true, and leaves with the reverse when
// it becomes false. Readers who ask for reduced motion see it appear and
// disappear at once. The content is rendered on the server either way;
// until Alpine starts it shows only if Present says so.
//
//	Presence("open", notice()).AnimationSlideFromTop()
package presence

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
