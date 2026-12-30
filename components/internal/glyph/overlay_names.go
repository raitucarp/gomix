package glyph

import lu "github.com/raitucarp/gomix/icons/lucide"

// The glyphs overlays draw on their window controls, such as a floating
// panel's maximize and restore buttons.
const (
	Maximize Name = "maximize"
	Restore  Name = "restore"
)

func init() {
	defaults[Maximize] = lu.LuMaximize2
	defaults[Restore] = lu.LuMinimize2
}
