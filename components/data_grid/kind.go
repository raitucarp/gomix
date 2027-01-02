package data_grid

// Kind is what a column holds, which decides how its cells are drawn,
// lined up, sorted and filtered.
type Kind string

const (
	// KindText holds words: lined up at the start, sorted in alphabetical
	// order, filtered by the rows that contain the filter's words.
	KindText Kind = "text"
	// KindNumber holds numbers: formatted in the page's language, lined up
	// at the end with digits of equal width, filtered by the number.
	KindNumber Kind = "number"
	// KindDate holds dates: formatted in the page's language, filtered by
	// the day.
	KindDate Kind = "date"
	// KindBadge holds one of a few values, each drawn as a badge and
	// filtered by picking one.
	KindBadge Kind = "badge"
	// KindCustom holds whatever its render function draws, such as the
	// actions of a row; it cannot be sorted or filtered.
	KindCustom Kind = "custom"
)
