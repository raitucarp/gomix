package ui

import "github.com/raitucarp/gomix/styles"

// ForcedColorsKeep styles a part in forced-colours mode with props and
// keeps the colours they give it, for a part whose colour is what it
// shows, such as the filled part of a progress bar or a colour swatch.
// Give it system colours (value.SystemHighlight, ...) so the part stays in
// the reader's palette.
func ForcedColorsKeep(props ...styles.ApplyProp) styles.ApplyProp {
	return styles.ForcedColors(append([]styles.ApplyProp{styles.ForcedColorAdjustNone()}, props...)...)
}
