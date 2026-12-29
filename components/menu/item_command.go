package menu

// ItemCommandComponent is the keyboard shortcut shown at the end of an
// item.
type ItemCommandComponent struct {
	element *HtmlElement
}

// ItemCommand renders the keyboard shortcut of an item, such as "Ctrl N".
// It only shows the shortcut: the page binds the keys.
func ItemCommand(keys string) *ItemCommandComponent {
	element := Kbd(Text(keys)).Element()
	recipe.Part(element, partItemCommand)
	return &ItemCommandComponent{element: element}
}

// Element returns the item command's element.
func (command *ItemCommandComponent) Element() *HtmlElement { return command.element }
