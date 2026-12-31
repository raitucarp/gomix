package behavior

import (
	"fmt"
	"io/fs"
	"strings"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

// ScriptMessage names a message a component's script says in the browser,
// once it knows the values, such as "files-chosen" for "3 files chosen".
// The server writes the message's template, in the page's language, on the
// part the data object is attached to, and the script says it with
// this.$gomixSay("files-chosen", { count: 3 }), which picks the plural
// form and fills in the values. So a script never holds words of its own.
type ScriptMessage string

// scriptMessagePrefix starts the name of the attribute that holds a
// message's template: data-message-files-chosen.
const scriptMessagePrefix = "data-message-"

// Attach writes the message's template on target, in the language of the
// page target is rendered in.
func (message ScriptMessage) Attach(target *element.HtmlElement, template i18n.Template) {
	target.TemplateTranslation(scriptMessagePrefix+string(message), template)
}

// Name returns the message's name.
func (message ScriptMessage) Name() string { return string(message) }

// CheckMessages reports whether the script of data says every message
// through $gomixSay, naming it as a quoted literal, either in the call or
// in a list the call picks from. Component tests call it beside
// CheckScript, so a message renamed on one side fails the build rather
// than the browser.
func CheckMessages(files fs.FS, data ScriptData, messages ...ScriptMessage) error {
	source, err := scriptOf(files, data)
	if err != nil {
		return err
	}
	if len(messages) > 0 && !strings.Contains(source, "$"+string(sayMagic)+"(") {
		return fmt.Errorf("%s.js says nothing with $%s", data, sayMagic)
	}
	for _, message := range messages {
		if !strings.Contains(source, `"`+string(message)+`"`) {
			return fmt.Errorf("%s.js does not name the %s message", data, message)
		}
	}
	return nil
}
