package combobox

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"strings"
)

// ItemComponent is one option of a combobox.
type ItemComponent struct {
	value   string
	label   string
	element *element.HtmlElement
	text    *element.HtmlElement
}

// Item renders an option. value is what the combobox submits; label is
// what the option shows, what typing matches and what fills the input once
// chosen. A server answering a Remote combobox renders its options with
// Item too.
func Item(value string, label string) *ItemComponent {
	theElement := element.Div().Element()
	recipe.Part(theElement, partItem)
	theElement.Role("option")
	theElement.AddAttribute("data-option", "")
	theElement.AddAttribute("data-value", value)
	theElement.AddAttribute("data-label", label)
	theElement.Aria("selected", "false")
	optionBinding.Bind(theElement)

	text := element.Span(element.Text(label)).Element()
	recipe.Part(text, partItemText)
	indicator := glyph.Render(ui.GlyphCheck)
	recipe.Part(indicator, partItemIndicator)
	theElement.Children(text, indicator)
	return &ItemComponent{value: value, label: label, element: theElement, text: text}
}

// Description adds a line of secondary text under the label.
func (item *ItemComponent) Description(description string) *ItemComponent {
	line := element.Span(element.Text(description)).Element()
	recipe.Part(line, partItemDescription)
	item.text.Children(line)
	return item
}

// Icon shows an icon before the label.
func (item *ItemComponent) Icon(icon components.IsComponent) *ItemComponent {
	holder := element.Span(icon.Element()).Element()
	recipe.Part(holder, partItemIcon)
	holder.Aria("hidden", "true")
	item.element.GetNode().InsertBefore(holder.GetNode(), item.text.GetNode())
	return item
}

// Keywords are other words that find the option, such as "Holland" for
// the Netherlands.
func (item *ItemComponent) Keywords(keywords ...string) *ItemComponent {
	item.element.AddAttribute("data-keywords", strings.Join(keywords, " "))
	return item
}

// Disabled shows the option but keeps it from being highlighted or chosen.
func (item *ItemComponent) Disabled() *ItemComponent {
	item.element.Aria("disabled", "true")
	item.element.AddAttributeBool("data-disabled")
	return item
}

// render shows whether the option is chosen, for the first paint.
func (item *ItemComponent) render(selected bool) {
	if selected {
		item.element.Aria("selected", "true")
		item.element.AddAttributeBool("data-selected")
	} else {
		item.element.Aria("selected", "false")
		item.element.RemoveAttribute("data-selected")
	}
}

// Element returns the option's element.
func (item *ItemComponent) Element() *element.HtmlElement { return item.element }
