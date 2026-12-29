package toggle

// Variant is the look of a toggle.
type Variant string

const (
	// Ghost shows no fill until pressed or pointed at; it is the default.
	Ghost Variant = "ghost"
	// Outline draws a border, tinted with the palette when pressed.
	Outline Variant = "outline"
	// Solid is muted when released and filled with the palette's solid
	// colour when pressed.
	Solid Variant = "solid"
)
