package progress

import _ "embed"

// stylesheet paints the inside of the native progress element, which
// utilities cannot reach: the filled part, its stripes and the
// indeterminate sweep.
//
//go:embed stylesheet.css
var stylesheet string
