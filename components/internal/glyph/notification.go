package glyph

import lu "github.com/raitucarp/gomix/icons/lucide"

// The glyphs the notification centre draws: the bell that opens it.
const (
	Bell Name = "bell"
)

func init() {
	defaults[Bell] = lu.LuBell
}
