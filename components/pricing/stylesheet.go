package pricing

import _ "embed"

// stylesheet shows the prices of the period the switch chooses and marks
// the chosen option, which utilities cannot express.
//
//go:embed stylesheet.css
var stylesheet string
