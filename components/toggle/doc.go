// Package toggle renders a press button: a button that stays pressed or
// not, such as bold in a text editor. It is Open UI's press button and the
// WAI-ARIA toggle button.
//
// The button's pressed state is aria-pressed, rendered by the server and
// flipped on click by a small Alpine data object. A parent Alpine scope can
// bind the state with x-model.
//
//	Toggle(RenderGlyph(GlyphStar)).Label("Favourite").DefaultPressed().VariantOutline()
package toggle

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
