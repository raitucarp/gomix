package table

import "github.com/raitucarp/gomix/element"

// Align is how a column's content lines up within its cells.
type Align string

const (
	AlignStart  Align = "start"
	AlignCenter Align = "center"
	AlignEnd    Align = "end"
)

// Sort is the order a column's rows are sorted in, announced through
// aria-sort.
type Sort = element.AriaSorting

const (
	SortAscending  = element.AriaSortingAscending
	SortDescending = element.AriaSortingDescending
	SortOther      = element.AriaSortingOther
	SortNone       = element.AriaSortingNone
)
