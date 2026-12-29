package table

// Align is how a column's content lines up within its cells.
type Align string

const (
	AlignStart  Align = "start"
	AlignCenter Align = "center"
	AlignEnd    Align = "end"
)

// Sort is the order a column's rows are sorted in, announced through
// aria-sort.
type Sort string

const (
	SortAscending  Sort = "ascending"
	SortDescending Sort = "descending"
	SortOther      Sort = "other"
	SortNone       Sort = "none"
)
