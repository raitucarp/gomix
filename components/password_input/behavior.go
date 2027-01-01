package password_input

import (
	"embed"

	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/i18n"
)

//go:embed scripts
var scripts embed.FS

func init() { behavior.RegisterScripts("password-input", scripts) }

// passwordInputData is the data object of scripts/gomixPasswordInput.js.
const passwordInputData behavior.ScriptData = "gomixPasswordInput"

// Its bind objects, one per part.
const (
	inputBinding        behavior.ScriptBinding = "input"
	toggleBinding       behavior.ScriptBinding = "toggle"
	showGlyphBinding    behavior.ScriptBinding = "showGlyph"
	hideGlyphBinding    behavior.ScriptBinding = "hideGlyph"
	strengthBinding     behavior.ScriptBinding = "strength"
	meterBinding        behavior.ScriptBinding = "meter"
	strengthTextBinding behavior.ScriptBinding = "strengthText"
)

// options is the options object gomixPasswordInput takes.
type options struct {
	Visible bool     `json:"visible,omitempty"`
	Labels  []string `json:"labels,omitempty"`
}

// strengthMessages word the five ratings, weakest first, unless Strength
// is given labels of its own.
var strengthMessages = []struct {
	message  behavior.ScriptMessage
	template i18n.Template
}{
	{"too-weak", messages.Messages.Templates().TooWeak()},
	{"weak", messages.Messages.Templates().Weak()},
	{"fair", messages.Messages.Templates().Fair()},
	{"good", messages.Messages.Templates().Good()},
	{"strong", messages.Messages.Templates().Strong()},
}
