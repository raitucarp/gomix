package menu

import "github.com/raitucarp/gomix/element"

// ItemCommandComponent is the keyboard shortcut shown at the end of an
// item.
type ItemCommandComponent struct {
	element *element.HtmlElement
}

// ItemCommand renders the keyboard shortcut of an item, such as "Ctrl N".
// It only shows the shortcut: the page binds the keys.
func ItemCommand(keys string) *ItemCommandComponent {
	element := element.Kbd(element.Text(keys)).Element()
	recipe.Part(element, partItemCommand)
	return &ItemCommandComponent{element: element}
}

// Element returns the item command's element.
func (command *ItemCommandComponent) Element() *element.HtmlElement { return command.element }
