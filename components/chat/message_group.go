package chat

// MessageGroupComponent is several messages in a row from one author.
type MessageGroupComponent struct {
	element *HtmlElement
}

// MessageGroup renders messages one after another, closer together than
// separate messages. The avatar and author of the first message stand for
// the whole group: the later messages keep their room but hide them, and
// their author is still read by assistive technology.
func MessageGroup(messages ...*MessageComponent) *MessageGroupComponent {
	element := Div().Element()
	groupRecipe.Part(element, RootPart)
	for _, message := range messages {
		element.Children(message.Element())
	}
	return &MessageGroupComponent{element: element}
}

// Element returns the group's element.
func (group *MessageGroupComponent) Element() *HtmlElement { return group.element }

// groupRecipe is a message group's default look. Apps can extend it.
var groupRecipe = NewRecipe("chat-message-group",
	RecipeBase(RootStyle(Flex(), FlexCol(), Gap(1))),
)
