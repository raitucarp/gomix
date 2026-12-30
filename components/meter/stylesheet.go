package meter

import _ "embed"

// stylesheet paints the inside of the native meter element, which
// utilities cannot reach: the value, coloured by how good it is.
//
//go:embed stylesheet.css
var stylesheet string
