package selectbox

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
)

// checkmarkStyle draws the native picker's mark for the chosen option with
// the select's own check glyph, the one the scripted picker shows, instead
// of the browser's text tick. It sits at the end of the option, where the
// scripted picker puts it.
var checkmarkStyle = append(glyphMaskStyle(ui.GlyphCheck), styles.OrderLast(), styles.MsAuto())
