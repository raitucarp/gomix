package tags_input

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"strconv"
)

// RootComponent is a tags input: its tags, its text box and the template
// for new tags.
type RootComponent struct {
	element  *element.HtmlElement
	control  *element.HtmlElement
	input    *element.HtmlElement
	template *element.HtmlElement
	name     string
	values   []string
	disabled bool
	options  options
}

// Root renders an empty tags input whose delimiter is a comma.
func Root() *RootComponent {
	tags := &RootComponent{
		element: element.Div().Element(),
		control: element.Div().Element(),
		input:   element.Input().Type(element.TextInputType).Element(),
		options: options{Delimiter: ","},
	}
	recipe.Part(tags.element, ui.RootPart)
	recipe.Part(tags.control, partControl)
	controlBinding.Bind(tags.control)
	recipe.Part(tags.input, partInput)
	tags.input.AddAttribute("autocomplete", "off")
	inputBinding.Bind(tags.input)

	tags.template = element.Template(item("", "")).Element()
	recipe.Part(tags.template, partItemTemplate)

	region := element.Span().Element()
	recipe.Part(region, partLiveRegion)
	region.AddAttribute("aria-live", "polite")
	region.Role("status")

	tags.element.Children(tags.control, tags.template, region)
	tags.render()
	return tags
}

// render rebuilds the control from the tags and the text box, and the
// behaviour from the options.
func (tags *RootComponent) render() {
	node := tags.control.GetNode()
	for child := node.FirstChild; child != nil; child = node.FirstChild {
		node.RemoveChild(child)
	}
	for _, value := range tags.values {
		tag := item(value, tags.name)
		if tags.disabled {
			disable(tag)
		}
		tags.control.Children(tag)
	}
	tags.control.Children(tags.input)
	tagsInputData.Attach(tags.element, tags.options)
	for _, said := range tagsInputMessages {
		said.message.Attach(tags.element, said.template)
	}
}

// Name names the tags in the submitted form: each tag submits as its own
// value under name. Without JavaScript the text box submits its text under
// the same name.
func (tags *RootComponent) Name(name string) *RootComponent {
	tags.name = name
	tags.input.AddAttribute("name", name)
	tags.render()
	return tags
}

// Id sets the text box's id, for a label's for attribute.
func (tags *RootComponent) Id(id element.ElementIdentifier) *RootComponent {
	tags.input.AddAttribute("id", string(id))
	return tags
}

// DefaultValue sets the tags the input starts with.
func (tags *RootComponent) DefaultValue(values ...string) *RootComponent {
	tags.values = values
	tags.render()
	return tags
}

// Placeholder sets the hint shown in the empty text box.
func (tags *RootComponent) Placeholder(text string) *RootComponent {
	tags.input.AddAttribute("placeholder", text)
	return tags
}

// Label names the text box for assistive technology, e.g. "Topics".
func (tags *RootComponent) Label(label string) *RootComponent {
	tags.input.Aria("label", label)
	return tags
}

// Delimiter sets the text that separates tags as they are typed or
// pasted; the default is a comma. An empty delimiter adds tags only on
// Enter, and splits pasted text on new lines.
func (tags *RootComponent) Delimiter(delimiter string) *RootComponent {
	tags.options.Delimiter = delimiter
	tags.render()
	return tags
}

// Maximum limits the number of tags.
func (tags *RootComponent) Maximum(count int) *RootComponent {
	tags.options.Maximum = count
	tags.element.AddAttribute("data-max", strconv.Itoa(count))
	tags.render()
	return tags
}

// Pattern accepts only tags matching the regular expression pattern in
// full, e.g. `[a-z-]+`. A rejected tag stays in the text box and marks the
// input invalid.
func (tags *RootComponent) Pattern(pattern string) *RootComponent {
	tags.options.Pattern = pattern
	tags.render()
	return tags
}

// AllowDuplicates accepts a tag that is already present.
func (tags *RootComponent) AllowDuplicates() *RootComponent {
	tags.options.AllowDuplicates = true
	tags.render()
	return tags
}

// Disabled keeps tags from being added or removed and leaves them out of
// the submitted form.
func (tags *RootComponent) Disabled() *RootComponent {
	tags.input.AddAttributeBool("disabled")
	tags.element.AddAttributeBool("data-disabled")
	tags.disabled = true
	tags.render()
	return tags
}

// disable disables the hidden input and the remove button of a tag, so a
// disabled tags input submits nothing.
func disable(tag *element.HtmlElement) {
	for part := tag.GetNode().FirstChild; part != nil; part = part.NextSibling {
		if part.Data == "input" || part.Data == "button" {
			element.CreateElementByNode(part).AddAttributeBool("disabled")
		}
	}
}

// ReadOnly shows the tags without letting them change; they still submit.
func (tags *RootComponent) ReadOnly() *RootComponent {
	tags.input.AddAttributeBool("readonly")
	tags.element.AddAttributeBool("data-readonly")
	return tags
}

// Invalid marks the tags as failing validation.
func (tags *RootComponent) Invalid() *RootComponent {
	tags.input.Aria("invalid", "true")
	tags.element.AddAttributeBool("data-invalid")
	return tags
}

// Variant sets the look of the control.
func (tags *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(tags.element, ui.KeyVariant, string(variant))
	return tags
}

// Size sets the tags input's size.
func (tags *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(tags.element, ui.KeySize, string(size))
	return tags
}

// Palette sets the colour of the tags and the focus ring.
func (tags *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(tags.element, palette)
	return tags
}

// Element returns the tags input's element.
func (tags *RootComponent) Element() *element.HtmlElement { return tags.element }

// Component returns the tags input for utility styles.
func (tags *RootComponent) Component() *components.Comp { return &components.Comp{El: tags.element} }
