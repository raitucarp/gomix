package chat

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a chat: a header, a log of messages and a composer,
// stacked to fill the chat's height.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders a chat holding children, usually a Header, a Log and a
// Composer. Give the chat a height, or place it in one, and the log
// scrolls between the header and the composer.
func Root(children ...components.IsComponent) *RootComponent {
	part := element.Section().Element()
	recipe.Part(part, ui.RootPart)
	for _, child := range children {
		part.Children(child.Element())
	}
	return &RootComponent{element: part}
}

// Label names the chat for assistive technology, such as the person or
// the topic of the conversation.
func (chat *RootComponent) Label(label string) *RootComponent {
	chat.element.Aria("label", label)
	return chat
}

// Variant sets the look of the chat's frame.
func (chat *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(chat.element, ui.KeyVariant, string(variant))
	return chat
}

// Element returns the chat's element.
func (chat *RootComponent) Element() *element.HtmlElement { return chat.element }

// Component returns the chat for utility styles.
func (chat *RootComponent) Component() *components.Comp { return &components.Comp{El: chat.element} }
