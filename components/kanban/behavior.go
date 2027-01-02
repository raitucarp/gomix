package kanban

import (
	"embed"

	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/i18n"
)

//go:embed scripts
var scripts embed.FS

func init() { behavior.RegisterScripts("kanban", scripts) }

// kanbanData is the data object of scripts/gomixKanban.js, on the root.
const kanbanData behavior.ScriptData = "gomixKanban"

// The bind objects of gomixKanban.
const (
	cardBinding     behavior.ScriptBinding = "card"
	listBinding     behavior.ScriptBinding = "list"
	moveFormBinding behavior.ScriptBinding = "moveForm"
)

// The messages gomixKanban says, with the templates they come from.
var kanbanMessages = []struct {
	message  behavior.ScriptMessage
	template i18n.Template
}{
	{"card-picked-up", messages.Messages.Templates().CardPickedUp()},
	{"card-moved", messages.Messages.Templates().CardMoved()},
	{"move-cancelled", messages.Messages.Templates().MoveCancelled()},
}

// options is the options object gomixKanban takes: none yet.
type options struct{}
