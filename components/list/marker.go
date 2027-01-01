package list

import "github.com/raitucarp/gomix/components/ui"

// MarkerStyle is the bullet or numbering drawn before each item: a CSS
// list-style-type.
type MarkerStyle string

const (
	MarkerDisc               MarkerStyle = "disc"
	MarkerCircle             MarkerStyle = "circle"
	MarkerSquare             MarkerStyle = "square"
	MarkerDecimal            MarkerStyle = "decimal"
	MarkerDecimalLeadingZero MarkerStyle = "decimal-leading-zero"
	MarkerLowerAlpha         MarkerStyle = "lower-alpha"
	MarkerUpperAlpha         MarkerStyle = "upper-alpha"
	MarkerLowerRoman         MarkerStyle = "lower-roman"
	MarkerUpperRoman         MarkerStyle = "upper-roman"
	// MarkerNone draws no markers and removes the indent they need.
	MarkerNone MarkerStyle = "none"
)

// markerStyles lists every marker style, for the recipe.
var markerStyles = []MarkerStyle{
	MarkerDisc, MarkerCircle, MarkerSquare, MarkerDecimal, MarkerDecimalLeadingZero,
	MarkerLowerAlpha, MarkerUpperAlpha, MarkerLowerRoman, MarkerUpperRoman,
}

// keyMarker is the variant key of the marker style, rendered as
// data-marker.
const keyMarker ui.VariantKey = "marker"
