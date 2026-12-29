package combobox

// Filter is how typed text matches an option's label.
type Filter string

const (
	// FilterContains matches labels that contain the text anywhere.
	FilterContains Filter = "contains"
	// FilterStartsWith matches labels that start with the text.
	FilterStartsWith Filter = "startsWith"
	// FilterWords matches labels that contain every typed word.
	FilterWords Filter = "words"
)
