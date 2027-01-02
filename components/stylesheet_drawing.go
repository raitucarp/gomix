package components

// StylesheetDrawingAttribute marks a decorative, single-colour drawing,
// such as an icon, that the page draws from its shared stylesheet instead
// of its markup. The drawing goes into the stylesheet once, as a mask
// painted in the colour of the text, and the markup keeps only a class.
// Its value, a StylesheetDrawingPlace, says which element carries the
// class. The page removes the attribute as it renders.
const StylesheetDrawingAttribute = "data-gomix-stylesheet-drawing"

// StylesheetDrawingPlace is where a drawing drawn from the stylesheet
// shows.
type StylesheetDrawingPlace string

const (
	// StylesheetDrawingInPlace draws it where it is, as an empty element
	// that keeps the drawing's classes and data attributes.
	StylesheetDrawingInPlace StylesheetDrawingPlace = "in-place"
	// StylesheetDrawingBeforeParent draws it before the content of the
	// element holding it, as that element's ::before, and leaves no element
	// of its own. It needs to be the first thing in that element.
	StylesheetDrawingBeforeParent StylesheetDrawingPlace = "before-parent"
)
