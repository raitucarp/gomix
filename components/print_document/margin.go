package print_document

// Margin is the space round the content of every printed page.
type Margin string

const (
	// MarginNone prints to the edge of the paper, as far as the printer
	// can.
	MarginNone Margin = "none"
	// MarginNarrow leaves one centimetre.
	MarginNarrow Margin = "narrow"
	// MarginNormal leaves two centimetres; it is the default.
	MarginNormal Margin = "normal"
	// MarginWide leaves three centimetres, room for notes or binding.
	MarginWide Margin = "wide"
)
