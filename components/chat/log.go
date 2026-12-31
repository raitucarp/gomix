package chat

// LogComponent is the scrolling list of a chat's messages.
type LogComponent struct {
	element *HtmlElement
}

// Log renders the messages of a conversation, oldest first, with day
// dividers and a typing indicator among them. It is a live region named
// "Conversation": assistive technology reads each message added to it. It
// can be scrolled with the keyboard, and a script keeps it scrolled to
// the newest message while the reader is there.
func Log(children ...IsComponent) *LogComponent {
	element := Div().Element()
	recipe.Part(element, partLog)
	element.Role("log")
	element.AriaTranslation("label", Messages.Conversation())
	element.AddAttribute("tabindex", "0")
	for _, child := range children {
		element.Children(child.Element())
	}
	return &LogComponent{element: element}
}

// Id sets the log's id, which htmx can target to add messages at its end.
func (log *LogComponent) Id(identifier string) *LogComponent {
	log.element.AddAttribute("id", identifier)
	return log
}

// Label renames the log for assistive technology, in place of
// "Conversation".
func (log *LogComponent) Label(label string) *LogComponent {
	log.element.Aria("label", label)
	return log
}

// Element returns the log's element.
func (log *LogComponent) Element() *HtmlElement { return log.element }

// Component returns the log for utility styles.
func (log *LogComponent) Component() *Comp { return &Comp{El: log.element} }
