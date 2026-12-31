package chat

// MessageAvatarComponent holds the picture of a message's author.
type MessageAvatarComponent struct {
	element *HtmlElement
}

// MessageAvatar renders avatar, usually an Avatar, beside a message. The
// author's name is written in MessageAuthor, so the avatar is hidden from
// assistive technology.
func MessageAvatar(avatar IsComponent) *MessageAvatarComponent {
	element := Div().Element()
	messageRecipe.Part(element, partAvatar)
	element.Children(avatar.Element())
	element.Aria("hidden", "true")
	return &MessageAvatarComponent{element: element}
}

// Element returns the avatar's element.
func (avatar *MessageAvatarComponent) Element() *HtmlElement { return avatar.element }

// MessageAuthorComponent is the name of a message's author.
type MessageAuthorComponent struct {
	element *HtmlElement
}

// MessageAuthor renders the author's name above a message.
func MessageAuthor(children ...IsComponent) *MessageAuthorComponent {
	element := Span().Element()
	messageRecipe.Part(element, partAuthor)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &MessageAuthorComponent{element: element}
}

// Element returns the author's element.
func (author *MessageAuthorComponent) Element() *HtmlElement { return author.element }

// MessageContentComponent is the text of a message.
type MessageContentComponent struct {
	element *HtmlElement
}

// MessageContent renders what a message says, in a bubble in the bubble
// look. Line breaks in its text are kept. A message may hold several, for
// several messages in a row.
func MessageContent(children ...IsComponent) *MessageContentComponent {
	element := Div().Element()
	messageRecipe.Part(element, partContent)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &MessageContentComponent{element: element}
}

// Element returns the content's element.
func (content *MessageContentComponent) Element() *HtmlElement { return content.element }

// Component returns the content for utility styles.
func (content *MessageContentComponent) Component() *Comp { return &Comp{El: content.element} }
