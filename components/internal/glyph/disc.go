package glyph

import lu "github.com/raitucarp/gomix/icons/lucide"

// Disc is the round mark of a selected radio button: a circle that the
// component fills with the text colour.
const Disc Name = "disc"

func init() {
	defaults[Disc] = lu.LuCircle
}
