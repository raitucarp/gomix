package print_document

// Orientation is which way round the paper is printed.
type Orientation string

const (
	// Portrait prints on upright pages; it is the default.
	Portrait Orientation = "portrait"
	// Landscape prints on pages turned on their side, for wide tables.
	Landscape Orientation = "landscape"
)
