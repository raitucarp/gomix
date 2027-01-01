package alert

import "github.com/raitucarp/gomix/components/ui"

// Status is what an alert reports. It sets the alert's glyph, its palette
// (which Palette can override) and how urgently it is announced.
type Status string

const (
	// StatusInfo is neutral information, in blue.
	StatusInfo Status = "info"
	// StatusSuccess reports something that went well, in green.
	StatusSuccess Status = "success"
	// StatusWarning asks for attention, in orange; it is announced at once.
	StatusWarning Status = "warning"
	// StatusError reports a failure, in red; it is announced at once.
	StatusError Status = "error"
	// StatusNeutral is a plain message, in gray.
	StatusNeutral Status = "neutral"
)

// statusLooks gives each status its glyph, palette and role.
var statusLooks = map[Status]struct {
	glyph   ui.GlyphName
	palette ui.Palette
	role    string
}{
	StatusInfo:    {ui.GlyphInfo, ui.PaletteBlue, "status"},
	StatusSuccess: {ui.GlyphSuccess, ui.PaletteGreen, "status"},
	StatusWarning: {ui.GlyphWarning, ui.PaletteOrange, "alert"},
	StatusError:   {ui.GlyphError, ui.PaletteRed, "alert"},
	StatusNeutral: {ui.GlyphInfo, ui.PaletteGray, "status"},
}
