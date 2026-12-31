package tags_input

import "github.com/raitucarp/gomix/i18n"

// item renders one tag: its text, the hidden input that submits it, and the
// button that removes it, hidden until the behaviour script runs. An empty
// text renders the template the script copies for new tags; it then also
// leaves the input unnamed, as the script names it.
func item(text string, name string) *HtmlElement {
	label := Span(Text(text)).Element()
	recipe.Part(label, partItemText)

	value := Input().Type(HiddenInputType).Value(text).Element()
	recipe.Part(value, partItemValue)
	if name != "" {
		value.AddAttribute("name", name)
	}

	remove := Button().Type(ButtonTypeButton).Element()
	remove.Children(GlyphRender(GlyphClose))
	recipe.Part(remove, partDeleteTrigger)
	remove.AddAttribute("tabindex", "-1") // Backspace and Delete remove tags from the keyboard
	remove.AriaTranslation("label", removeLabel(text))
	remove.AddAttributeBool("hidden") // shown once the script runs
	deleteTriggerBinding.Bind(remove)

	element := Span(label).Element()
	element.Children(value, remove)
	recipe.Part(element, partItem)
	element.AddAttribute("data-value", text)
	return element
}

// removeLabel names a tag's remove button by the tag; the script names
// the buttons of tags it adds the same way.
func removeLabel(text string) i18n.Phrase {
	if text == "" {
		return Messages.Remove()
	}
	return Messages.RemoveItem(text)
}
