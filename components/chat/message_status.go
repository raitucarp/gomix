package chat

import "github.com/raitucarp/gomix/i18n"

// MessageStatusComponent is how far a message has got.
type MessageStatusComponent struct {
	element *HtmlElement
}

// MessageStatus renders status below a message: an icon, and its name for
// assistive technology, such as "Read".
func MessageStatus(status Status) *MessageStatusComponent {
	element := Span().Element()
	messageRecipe.Part(element, partStatus)
	element.AddAttribute("data-status", string(status))
	if description, known := statusDescriptions[status]; known {
		// The page replaces a translation's own element with its text, so
		// the label is an element around it.
		label := Span().Element()
		messageRecipe.Part(label, partStatusLabel)
		label.Children(Translation(description.phrase))
		element.Children(GlyphRender(description.glyph), label)
	}
	return &MessageStatusComponent{element: element}
}

// Element returns the status's element.
func (status *MessageStatusComponent) Element() *HtmlElement { return status.element }

// statusDescription is the icon and the name of a status.
type statusDescription struct {
	glyph  GlyphName
	phrase i18n.Phrase
}

// statusDescriptions describe each status.
var statusDescriptions = map[Status]statusDescription{
	StatusSending:   {GlyphClock, Messages.MessageSending()},
	StatusSent:      {GlyphCheck, Messages.MessageSent()},
	StatusDelivered: {GlyphCheckCheck, Messages.MessageDelivered()},
	StatusRead:      {GlyphCheckCheck, Messages.MessageRead()},
	StatusFailed:    {GlyphError, Messages.MessageFailed()},
}
