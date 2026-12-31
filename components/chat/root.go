package chat

// RootComponent is a chat: a header, a log of messages and a composer,
// stacked to fill the chat's height.
type RootComponent struct {
	element *HtmlElement
}

// Root renders a chat holding children, usually a Header, a Log and a
// Composer. Give the chat a height, or place it in one, and the log
// scrolls between the header and the composer.
func Root(children ...IsComponent) *RootComponent {
	element := Section().Element()
	recipe.Part(element, RootPart)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &RootComponent{element: element}
}

// Label names the chat for assistive technology, such as the person or
// the topic of the conversation.
func (chat *RootComponent) Label(label string) *RootComponent {
	chat.element.Aria("label", label)
	return chat
}

// Variant sets the look of the chat's frame.
func (chat *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(chat.element, KeyVariant, string(variant))
	return chat
}

// Element returns the chat's element.
func (chat *RootComponent) Element() *HtmlElement { return chat.element }

// Component returns the chat for utility styles.
func (chat *RootComponent) Component() *Comp { return &Comp{El: chat.element} }
