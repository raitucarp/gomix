// Package clipboard renders a value with a button that copies it.
//
// The trigger copies the root's value with the browser's clipboard, then
// marks the root and its parts with data-copied for a moment, so the
// indicator can show a check mark, and announces "Copied" politely to
// screen readers. The root dispatches a bubbling "clipboard-copy" event
// after each copy.
//
//	Clipboard("npm install gomix",
//		ClipboardInput(),
//		ClipboardTrigger(),
//	).Timeout(3 * time.Second)
package clipboard

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/internal/messages -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
