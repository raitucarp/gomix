package toast

import _ "embed"

// stylesheet slides toasts in and out, which utilities cannot express.
//
//go:embed stylesheet.css
var stylesheet string
