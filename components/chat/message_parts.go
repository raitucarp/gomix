package chat

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// MessageAvatarComponent holds the picture of a message's author.
type MessageAvatarComponent struct {
	element *element.HtmlElement
}

// MessageAvatar renders avatar, usually an Avatar, beside a message. The
// author's name is written in MessageAuthor, so the avatar is hidden from
// assistive technology.
func MessageAvatar(avatar components.IsComponent) *MessageAvatarComponent {
	part := element.Div().Element()
	messageRecipe.Part(part, partAvatar)
	part.Children(avatar.Element())
	part.Aria("hidden", "true")
	return &MessageAvatarComponent{element: part}
}

// Element returns the avatar's element.
func (avatar *MessageAvatarComponent) Element() *element.HtmlElement { return avatar.element }

// MessageAuthorComponent is the name of a message's author.
type MessageAuthorComponent struct {
	element *element.HtmlElement
}

// MessageAuthor renders the author's name above a message.
func MessageAuthor(children ...components.IsComponent) *MessageAuthorComponent {
	part := element.Span().Element()
	messageRecipe.Part(part, partAuthor)
	for _, child := range children {
		part.Children(child.Element())
	}
	return &MessageAuthorComponent{element: part}
}

// Element returns the author's element.
func (author *MessageAuthorComponent) Element() *element.HtmlElement { return author.element }

// MessageContentComponent is the text of a message.
type MessageContentComponent struct {
	element *element.HtmlElement
}

// MessageContent renders what a message says, in a bubble in the bubble
// look. Line breaks in its text are kept. A message may hold several, for
// several messages in a row.
func MessageContent(children ...components.IsComponent) *MessageContentComponent {
	part := element.Div().Element()
	messageRecipe.Part(part, partContent)
	for _, child := range children {
		part.Children(child.Element())
	}
	return &MessageContentComponent{element: part}
}

// Element returns the content's element.
func (content *MessageContentComponent) Element() *element.HtmlElement { return content.element }

// Component returns the content for utility styles.
func (content *MessageContentComponent) Component() *components.Comp {
	return &components.Comp{El: content.element}
}
