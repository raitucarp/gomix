package glyph

import lu "github.com/raitucarp/gomix/icons/lucide"

// Glyphs drawn by the typography components: the mark after an external
// link and the quotation mark of a blockquote.
const (
	ExternalLink Name = "external-link"
	Quote        Name = "quote"
)

func init() {
	defaults[ExternalLink] = lu.LuExternalLink
	defaults[Quote] = lu.LuQuote
}
