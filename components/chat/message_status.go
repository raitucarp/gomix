package chat

import (
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

// MessageStatusComponent is how far a message has got.
type MessageStatusComponent struct {
	element *element.HtmlElement
}

// MessageStatus renders status below a message: an icon, and its name for
// assistive technology, such as "Read".
func MessageStatus(status Status) *MessageStatusComponent {
	part := element.Span().Element()
	messageRecipe.Part(part, partStatus)
	part.AddAttribute("data-status", string(status))
	if description, known := statusDescriptions[status]; known {
		// The page replaces a translation's own element with its text, so
		// the label is an element around it.
		label := element.Span().Element()
		messageRecipe.Part(label, partStatusLabel)
		label.Children(element.Translation(description.phrase))
		part.Children(glyph.Render(description.glyph), label)
	}
	return &MessageStatusComponent{element: part}
}

// Element returns the status's element.
func (status *MessageStatusComponent) Element() *element.HtmlElement { return status.element }

// statusDescription is the icon and the name of a status.
type statusDescription struct {
	glyph  ui.GlyphName
	phrase i18n.Phrase
}

// statusDescriptions describe each status.
var statusDescriptions = map[Status]statusDescription{
	StatusSending:   {ui.GlyphClock, messages.Messages.MessageSending()},
	StatusSent:      {ui.GlyphCheck, messages.Messages.MessageSent()},
	StatusDelivered: {ui.GlyphCheckCheck, messages.Messages.MessageDelivered()},
	StatusRead:      {ui.GlyphCheckCheck, messages.Messages.MessageRead()},
	StatusFailed:    {ui.GlyphError, messages.Messages.MessageFailed()},
}
