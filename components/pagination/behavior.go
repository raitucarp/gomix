package pagination

import "embed"

//go:embed scripts
var scripts embed.FS

func init() { RegisterScripts("pagination", scripts) }

// paginationData is the data object of scripts/gomixPagination.js, on the
// root of a pagination without links.
const paginationData ScriptData = "gomixPagination"

// The bind objects of gomixPagination.
const (
	pageBinding     ScriptBinding = "pageItem"
	ellipsisBinding ScriptBinding = "ellipsis"
	previousBinding ScriptBinding = "previous"
	nextBinding     ScriptBinding = "next"
	pageTextBinding ScriptBinding = "pageText"
)

// The messages gomixPagination says: a page's label, and where the reader
// is among the pages.
const (
	pageNumberMessage ScriptMessage = "page-number"
	pageOfMessage     ScriptMessage = "page-of"
)

// paginationOptions is the options object gomixPagination takes.
type paginationOptions struct {
	Page          int `json:"page"`
	TotalPages    int `json:"totalPages"`
	SiblingCount  int `json:"siblingCount"`
	BoundaryCount int `json:"boundaryCount"`
}
