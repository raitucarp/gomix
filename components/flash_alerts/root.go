package flash_alerts

import (
	"net/http"

	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/alert"
	"github.com/raitucarp/gomix/components/stack"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

// Requested is what answers a request: a page or a fragment.
type Requested interface {
	Request() *http.Request
}

// statuses are the alert statuses of the flash levels.
var statuses = map[gomix.FlashLevel]alert.Status{
	gomix.FlashSuccess: alert.StatusSuccess,
	gomix.FlashInfo:    alert.StatusInfo,
	gomix.FlashWarning: alert.StatusWarning,
	gomix.FlashError:   alert.StatusError,
}

// Root shows the flash messages waiting in the session of from's request,
// each as an Alert of its level, and forgets them, so a reload shows them
// no more. With no message waiting it draws an empty stack, which keeps
// its place for htmx to swap messages into.
func Root(from Requested) components.IsComponent {
	messages := gomix.TakeFlashMessages(from)
	alerts := make([]components.IsComponent, 0, len(messages))
	for _, message := range messages {
		status, known := statuses[message.Level]
		if !known {
			status = alert.StatusInfo
		}
		alerts = append(alerts, alert.Root(alert.Title(text(message))).Status(status))
	}
	return stack.Root(alerts...).Gap(2)
}

// text is what a message says: its phrase, in the page's language, or its
// text.
func text(message gomix.FlashMessage) components.IsComponent {
	if message.Phrase != "" {
		if phrase, found := i18n.Decode(message.Phrase); found {
			return element.Translation(phrase)
		}
	}
	return element.Text(message.Text)
}
