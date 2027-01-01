package selectbox

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// ItemComponent is one option of a select. It renders twice: as an option
// of the native select, showing its label, and as an option of the
// scripted picker, which can also show an icon and a description.
type ItemComponent struct {
	value   string
	label   string
	rich    bool
	option  *element.HtmlElement
	element *element.HtmlElement
	text    *element.HtmlElement
}

// Item renders an option. value is what the select submits; label is what
// the option shows, and what typing matches.
func Item(value string, label string) *ItemComponent {
	option := element.Option(element.Text(label)).Value(value).Element()
	recipe.Part(option, partNativeOption)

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
	return &ItemComponent{value: value, label: label, option: option, element: theElement, text: text}
}

// Description adds a line of secondary text under the label. Only the
// scripted picker can show it, so the select uses that picker.
func (item *ItemComponent) Description(description string) *ItemComponent {
	line := element.Span(element.Text(description)).Element()
	recipe.Part(line, partItemDescription)
	item.text.Children(line)
	item.rich = true
	return item
}

// Icon shows an icon before the label. Only the scripted picker can show
// it, so the select uses that picker.
func (item *ItemComponent) Icon(icon components.IsComponent) *ItemComponent {
	holder := element.Span(icon.Element()).Element()
	recipe.Part(holder, partItemIcon)
	holder.Aria("hidden", "true")
	item.element.GetNode().InsertBefore(holder.GetNode(), item.text.GetNode())
	item.rich = true
	return item
}

// Disabled shows the option but keeps it from being chosen.
func (item *ItemComponent) Disabled() *ItemComponent {
	item.option.AddAttributeBool("disabled")
	item.element.Aria("disabled", "true")
	item.element.AddAttributeBool("data-disabled")
	return item
}

// render shows whether the option is selected, for the first paint.
func (item *ItemComponent) render(selected bool) {
	if selected {
		item.option.AddAttributeBool("selected")
		item.element.Aria("selected", "true")
		item.element.AddAttributeBool("data-selected")
	} else {
		item.option.RemoveAttribute("selected")
		item.element.Aria("selected", "false")
		item.element.RemoveAttribute("data-selected")
	}
}

// Element returns the option of the scripted picker.
func (item *ItemComponent) Element() *element.HtmlElement { return item.element }
