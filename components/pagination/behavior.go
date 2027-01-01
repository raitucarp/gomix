package pagination

import (
	"embed"
	"github.com/raitucarp/gomix/components/internal/behavior"
)

//go:embed scripts
var scripts embed.FS

func init() { behavior.RegisterScripts("pagination", scripts) }

// paginationData is the data object of scripts/gomixPagination.js, on the
// root of a pagination without links.
const paginationData behavior.ScriptData = "gomixPagination"

// The bind objects of gomixPagination.
const (
	pageBinding     behavior.ScriptBinding = "pageItem"
	ellipsisBinding behavior.ScriptBinding = "ellipsis"
	previousBinding behavior.ScriptBinding = "previous"
	nextBinding     behavior.ScriptBinding = "next"
	pageTextBinding behavior.ScriptBinding = "pageText"
)

// The messages gomixPagination says: a page's label, and where the reader
// is among the pages.
const (
	pageNumberMessage behavior.ScriptMessage = "page-number"
	pageOfMessage     behavior.ScriptMessage = "page-of"
)

// paginationOptions is the options object gomixPagination takes.
type paginationOptions struct {
	Page          int `json:"page"`
	TotalPages    int `json:"totalPages"`
	SiblingCount  int `json:"siblingCount"`
	BoundaryCount int `json:"boundaryCount"`
}
