package alert

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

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
	role    element.AriaRole
}{
	StatusInfo:    {ui.GlyphInfo, ui.PaletteBlue, element.AriaRoleStatus},
	StatusSuccess: {ui.GlyphSuccess, ui.PaletteGreen, element.AriaRoleStatus},
	StatusWarning: {ui.GlyphWarning, ui.PaletteOrange, element.AriaRoleAlert},
	StatusError:   {ui.GlyphError, ui.PaletteRed, element.AriaRoleAlert},
	StatusNeutral: {ui.GlyphInfo, ui.PaletteGray, element.AriaRoleStatus},
}
