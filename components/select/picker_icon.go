package selectbox

// pickerIconStyle draws the native select's arrow with the chevron the
// scripted picker's button shows, instead of the browser's triangle, and
// turns it over while the picker is open, as the scripted one does.
var pickerIconStyle = append(glyphMaskStyle(GlyphChevronDown), TransitionTransform())

// openPickerIconStyle turns the arrow over while the picker is open.
var openPickerIconStyle = Open(SelectPickerIcon(ScaleY(-100)))
