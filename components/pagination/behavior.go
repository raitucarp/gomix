package pagination

import "embed"

//go:embed scripts
var scripts embed.FS

func init() { RegisterScripts("pagination", scripts) }

// paginationData is the data object of scripts/gomixPagination.js, on the
// root of a pagination without links.
const paginationData ComponentData = "gomixPagination"

// The bind objects of gomixPagination.
const (
	pageBinding     ComponentBinding = "pageItem"
	ellipsisBinding ComponentBinding = "ellipsis"
	previousBinding ComponentBinding = "previous"
	nextBinding     ComponentBinding = "next"
	pageTextBinding ComponentBinding = "pageText"
)

// paginationOptions is the options object gomixPagination takes.
type paginationOptions struct {
	Page          int `json:"page"`
	TotalPages    int `json:"totalPages"`
	SiblingCount  int `json:"siblingCount"`
	BoundaryCount int `json:"boundaryCount"`
}
