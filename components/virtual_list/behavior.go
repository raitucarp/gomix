package virtual_list

import (
	"embed"

	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/i18n"
)

//go:embed scripts
var scripts embed.FS

func init() { behavior.RegisterScripts("virtual_list", scripts) }

// virtualListData is the data object of scripts/gomixVirtualList.js, on
// the root.
const virtualListData behavior.ScriptData = "gomixVirtualList"

// The bind objects of gomixVirtualList.
const (
	viewportBinding behavior.ScriptBinding = "viewport"
	listBinding     behavior.ScriptBinding = "list"
	moreBinding     behavior.ScriptBinding = "more"
)

// The messages gomixVirtualList says, with the templates they come from.
var virtualListMessages = []struct {
	message  behavior.ScriptMessage
	template i18n.Template
}{
	{"loading-more", messages.Messages.Templates().LoadingMore()},
	{"rows-loaded", messages.Messages.Templates().RowsLoaded()},
}

// options is the options object gomixVirtualList takes.
type options struct {
	Address   string `json:"address"`
	RowHeight int    `json:"rowHeight"`
	PageSize  int    `json:"pageSize"`
	Total     int    `json:"total"`
}
