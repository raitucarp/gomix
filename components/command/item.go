package command

import "strings"

// ItemComponent is one command of a palette.
type ItemComponent struct {
	element *HtmlElement
	text    *HtmlElement
}

// Item renders a command. value identifies it in the gomix-command event
// it dispatches when run; label is what it shows and what typing matches.
func Item(value string, label string) *ItemComponent {
	element := Div().Element()
	recipe.Part(element, partItem)
	element.Role("option")
	element.AddAttribute("data-option", "")
	element.AddAttribute("data-value", value)
	element.AddAttribute("data-label", label)
	element.Aria("selected", "false")
	optionBinding.Apply(element)

	text := Span(Text(label)).Element()
	recipe.Part(text, partItemText)
	element.Children(text)
	return &ItemComponent{element: element, text: text}
}

// Href makes the command go to address when run.
func (item *ItemComponent) Href(address string) *ItemComponent {
	item.element.AddAttribute("data-href", address)
	return item
}

// Icon shows an icon before the label.
func (item *ItemComponent) Icon(icon IsComponent) *ItemComponent {
	holder := Span(icon.Element()).Element()
	recipe.Part(holder, partItemIcon)
	holder.Aria("hidden", "true")
	item.element.GetNode().InsertBefore(holder.GetNode(), item.text.GetNode())
	return item
}

// Shortcut shows the keys that run the command elsewhere in the app, such
// as Shortcut("Ctrl", "S"). It only shows them: the app binds the keys.
func (item *ItemComponent) Shortcut(keys ...string) *ItemComponent {
	shortcut := Span().Element()
	recipe.Part(shortcut, partItemShortcut)
	for _, key := range keys {
		shortcut.Children(Kbd(Text(key)))
	}
	item.element.Children(shortcut)
	item.element.AddAttribute("aria-keyshortcuts", strings.Join(keys, "+"))
	return item
}

// Keywords are other words that find the command, such as "night" for a
// dark theme.
func (item *ItemComponent) Keywords(keywords ...string) *ItemComponent {
	item.element.AddAttribute("data-keywords", strings.Join(keywords, " "))
	return item
}

// Disabled shows the command but keeps it from being highlighted or run.
func (item *ItemComponent) Disabled() *ItemComponent {
	item.element.Aria("disabled", "true")
	item.element.AddAttributeBool("data-disabled")
	return item
}

// Element returns the command's element.
func (item *ItemComponent) Element() *HtmlElement { return item.element }
