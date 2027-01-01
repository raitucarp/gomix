package selectbox

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
)

// pickerIconStyle draws the native select's arrow with the chevron the
// scripted picker's button shows, instead of the browser's triangle, and
// turns it over while the picker is open, as the scripted one does.
var pickerIconStyle = append(glyphMaskStyle(ui.GlyphChevronDown), styles.TransitionTransform())

// openPickerIconStyle turns the arrow over while the picker is open.
var openPickerIconStyle = styles.Open(styles.SelectPickerIcon(styles.ScaleY(-100)))
