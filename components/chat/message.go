package chat

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// MessageComponent is one message of a conversation, or several in a row
// from the same author.
type MessageComponent struct {
	element  *element.HtmlElement
	contents []*element.HtmlElement
}

// Message renders a message from its parts, in any order: an avatar
// beside it; the author and time above it; one or more contents, each a
// bubble of its own; and a delivery status below it. It is an article, so
// assistive technology can move from message to message. A message is
// incoming unless Outgoing says it is the reader's own.
func Message(children ...components.IsComponent) *MessageComponent {
	message := &MessageComponent{element: element.Article().Element()}
	messageRecipe.Part(message.element, ui.RootPart)

	body := element.Div().Element()
	messageRecipe.Part(body, partBody)
	var header, footer *element.HtmlElement
	for _, child := range children {
		switch part := child.(type) {
		case *MessageAvatarComponent:
			message.element.Children(part.Element())
		case *MessageAuthorComponent, *MessageTimeComponent:
			if header == nil {
				header = element.Div().Element()
				messageRecipe.Part(header, partHeader)
			}
			header.Children(part.Element())
		case *MessageStatusComponent:
			if footer == nil {
				footer = element.Div().Element()
				messageRecipe.Part(footer, partFooter)
			}
			footer.Children(part.Element())
		case *MessageContentComponent:
			message.contents = append(message.contents, part.Element())
		default:
			message.contents = append(message.contents, child.Element())
		}
	}

	if header != nil {
		body.Children(header)
	}
	for _, content := range message.contents {
		body.Children(content)
	}
	if footer != nil {
		body.Children(footer)
	}
	message.element.Children(body)
	return message
}

// Outgoing marks the message as the reader's own: in the bubble look it
// sits at the end of the log, filled with the palette's colour.
func (message *MessageComponent) Outgoing() *MessageComponent {
	messageRecipe.Set(message.element, keyDirection, string(outgoing))
	return message
}

// Incoming marks the message as someone else's. It is the default.
func (message *MessageComponent) Incoming() *MessageComponent {
	messageRecipe.Set(message.element, keyDirection, string(incoming))
	return message
}

// Streaming marks the message as still being written, as when an
// assistant's answer arrives word by word: a caret blinks after its last
// content, and assistive technology waits for the message to be finished
// before reading it. Render the finished message without Streaming.
func (message *MessageComponent) Streaming() *MessageComponent {
	message.element.Aria("busy", "true")
	if count := len(message.contents); count > 0 {
		message.contents[count-1].AddAttributeBool(streamingAttribute)
	}
	return message
}

// Id sets the message's id, which htmx can target to replace it.
func (message *MessageComponent) Id(identifier element.ElementIdentifier) *MessageComponent {
	message.element.AddAttribute("id", string(identifier))
	return message
}

// Variant sets the message's look.
func (message *MessageComponent) Variant(variant MessageVariant) *MessageComponent {
	messageRecipe.Set(message.element, ui.KeyVariant, string(variant))
	return message
}

// Size sets the message's text size and the room around its content.
func (message *MessageComponent) Size(size Size) *MessageComponent {
	messageRecipe.Set(message.element, ui.KeySize, string(size))
	return message
}

// Palette sets the colour of the reader's own bubbles and of the read
// status.
func (message *MessageComponent) Palette(palette ui.Palette) *MessageComponent {
	ui.SetPalette(message.element, palette)
	return message
}

// Element returns the message's element.
func (message *MessageComponent) Element() *element.HtmlElement { return message.element }

// Component returns the message for utility styles.
func (message *MessageComponent) Component() *components.Comp {
	return &components.Comp{El: message.element}
}

// streamingAttribute marks the content a caret follows while a message is
// being written.
const streamingAttribute = "data-streaming"
