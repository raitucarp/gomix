package chat

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
)

// MessageGroupComponent is several messages in a row from one author.
type MessageGroupComponent struct {
	element *element.HtmlElement
}

// MessageGroup renders messages one after another, closer together than
// separate messages. The avatar and author of the first message stand for
// the whole group: the later messages keep their room but hide them, and
// their author is still read by assistive technology.
func MessageGroup(messages ...*MessageComponent) *MessageGroupComponent {
	part := element.Div().Element()
	groupRecipe.Part(part, ui.RootPart)
	for _, message := range messages {
		part.Children(message.Element())
	}
	return &MessageGroupComponent{element: part}
}

// Element returns the group's element.
func (group *MessageGroupComponent) Element() *element.HtmlElement { return group.element }

// groupRecipe is a message group's default look. Apps can extend it.
var groupRecipe = ui.NewRecipe("chat-message-group",
	ui.RecipeBase(ui.RootStyle(styles.Flex(), styles.FlexCol(), styles.Gap(1))),
)
