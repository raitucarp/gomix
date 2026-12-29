package command

// Filter is how typed text matches a command's label and keywords.
type Filter string

const (
	// FilterWords matches commands whose label or keywords contain every
	// typed word, in any order.
	FilterWords Filter = "words"
	// FilterContains matches commands whose label or keywords contain the
	// text as typed.
	FilterContains Filter = "contains"
	// FilterStartsWith matches commands whose label starts with the text.
	FilterStartsWith Filter = "startsWith"
)
