package selectbox

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"slices"
	"strings"
)

// RootComponent is a select: an optional label, the field (the native
// select, the scripted picker's button and an optional clear button) and
// the scripted picker's popover listbox.
type RootComponent struct {
	element      *element.HtmlElement
	control      *element.HtmlElement
	native       *element.HtmlElement
	trigger      *element.HtmlElement
	valueText    *element.HtmlElement
	content      *element.HtmlElement
	clear        *element.HtmlElement
	placeholder  *element.HtmlElement
	identifier   element.ElementIdentifier
	placeholding string
	items        []*ItemComponent
	defaults     []string
	options      engineOptions
}

// Root renders a select of items and groups of items. name is the field
// name forms submit the value under; it also gives the select's elements
// their ids, so it must be unique on the page. One value is chosen at a
// time unless Multiple is set.
func Root(name string, entries ...Entry) *RootComponent {
	field := &RootComponent{
		element:    element.Div().Element(),
		control:    element.Div().Element(),
		native:     element.Select().Name(name).Element(),
		trigger:    element.Button().Type(element.ButtonTypeButton).Element(),
		valueText:  element.Span().Element(),
		content:    element.Div().Element(),
		identifier: identifier(name),
	}
	recipe.Part(field.element, ui.RootPart)
	recipe.Part(field.control, partControl)
	recipe.Part(field.native, partNative)
	recipe.Part(field.trigger, partTrigger)
	recipe.Part(field.valueText, partValueText)
	recipe.Part(field.content, partContent)

	field.native.Id(field.identifier)
	nativeBinding.Bind(field.native)

	field.trigger.Id(field.identifier.Part("trigger"))
	field.trigger.Role("combobox")
	field.trigger.Aria("haspopup", "listbox")
	field.trigger.Aria("expanded", "false")
	field.trigger.Aria("controls", string(field.identifier+"-content"))
	triggerBinding.Bind(field.trigger)
	valueTextBinding.Bind(field.valueText)
	indicator := glyph.Render(ui.GlyphChevronDown)
	recipe.Part(indicator, partIndicator)
	field.trigger.Children(field.valueText, indicator)

	field.content.Id(field.identifier.Part("content"))
	field.content.Role("listbox")
	field.content.AddAttribute("popover", "manual")
	field.content.TabIndex(-1)
	contentBinding.Bind(field.content)

	for _, entry := range entries {
		field.native.Children(entry.native())
		field.content.Children(entry.Element())
		field.items = append(field.items, entry.items()...)
	}
	groups := 0
	for _, entry := range entries {
		if group, isGroup := entry.(*ItemGroupComponent); isGroup {
			id := field.identifier.Numbered("group", groups)
			group.label.Id(id)
			group.element.Aria("labelledby", string(id))
			groups++
		}
	}
	for index, item := range field.items {
		item.element.Id(field.identifier.Numbered("option", index))
	}

	field.control.Children(field.native, field.trigger)
	field.element.Children(field.control, field.content)
	behavior.Anchor(field.control, field.content, field.identifier.Part("control"), behavior.BottomStart)
	field.update()
	return field
}

// update renders the selection, on the native select, the options and the
// button's text, and gives the root its behaviour with the current options.
func (field *RootComponent) update() {
	selected := field.selection()
	var labels []string
	for _, item := range field.items {
		isSelected := slices.Contains(selected, item.value)
		item.render(isSelected)
		if isSelected {
			labels = append(labels, item.label)
		}
	}
	if field.placeholder != nil {
		field.placeholder.RemoveAttribute("selected")
		if len(selected) == 0 {
			field.placeholder.AddAttributeBool("selected")
		}
	}

	removeChildren(field.valueText)
	if len(labels) > 0 {
		field.valueText.Children(element.Text(strings.Join(labels, ", ")))
		field.valueText.RemoveAttribute("data-placeholder-shown")
	} else {
		field.valueText.Children(element.Text(field.placeholding))
		field.valueText.AddAttribute("data-placeholder-shown", "")
	}

	field.options.Value = nil
	if field.options.Multiple {
		field.options.Value = selected
	} else if len(selected) > 0 {
		field.options.Value = selected[0]
	}
	if field.clear != nil {
		field.clear.RemoveAttribute("hidden")
		if len(selected) == 0 {
			field.clear.AddAttributeBool("hidden")
		}
	}
	for _, item := range field.items {
		field.options.Custom = field.options.Custom || item.rich
	}
	selectData.Attach(field.element, field.options)
}

// selection is the values chosen when the page loads.
func (field *RootComponent) selection() []string {
	if !field.options.Multiple && len(field.defaults) > 1 {
		return field.defaults[:1]
	}
	return field.defaults
}

// Label shows a label above the field and names the field with it.
func (field *RootComponent) Label(text string) *RootComponent {
	label := element.Label(element.Text(text)).For(field.identifier).Element()
	recipe.Part(label, partLabel)
	label.Id(field.identifier.Part("label"))
	field.trigger.Aria("labelledby", string(field.identifier+"-label"))
	field.content.Aria("labelledby", string(field.identifier+"-label"))
	field.element.GetNode().InsertBefore(label.GetNode(), field.control.GetNode())
	return field
}

// Placeholder is shown in the field while nothing is chosen.
func (field *RootComponent) Placeholder(text string) *RootComponent {
	if field.placeholder == nil {
		field.placeholder = element.Option().Value("").Disabled().Element()
		field.placeholder.AddAttributeBool("hidden")
		node := field.native.GetNode()
		node.InsertBefore(field.placeholder.GetNode(), node.FirstChild)
	}
	removeChildren(field.placeholder)
	field.placeholder.Children(element.Text(text))
	field.placeholding = text
	field.valueText.AddAttribute("data-placeholder", text)
	field.update()
	return field
}

// DefaultValue chooses the options with the given values when the page
// loads; a single select takes the first.
func (field *RootComponent) DefaultValue(values ...string) *RootComponent {
	field.defaults = values
	field.update()
	return field
}

// Multiple lets the user choose several values. The scripted picker is
// used, since native selects cannot show several values in a field.
func (field *RootComponent) Multiple() *RootComponent {
	field.options.Multiple = true
	field.native.AddAttributeBool("multiple")
	field.content.Aria("multiselectable", "true")
	field.update()
	return field
}

// Clearable adds a button that clears the value.
func (field *RootComponent) Clearable() *RootComponent {
	if field.clear == nil {
		field.clear = element.Button(glyph.Render(ui.GlyphClose)).Type(element.ButtonTypeButton).Element()
		recipe.Part(field.clear, partClearTrigger)
		field.clear.AriaTranslation("label", messages.Messages.ClearSelection())
		clearTriggerBinding.Bind(field.clear)
		field.control.Children(field.clear)
	}
	field.update()
	return field
}

// CustomPicker always uses the scripted picker, even where the browser can
// style its native one, e.g. to match the other fields of a form.
func (field *RootComponent) CustomPicker() *RootComponent {
	field.options.Custom = true
	field.update()
	return field
}

// Placement sets where the scripted picker opens, relative to the field.
func (field *RootComponent) Placement(placement behavior.Placement) *RootComponent {
	behavior.Anchor(field.control, field.content, field.identifier.Part("control"), placement)
	return field
}

// Disabled keeps the select from being changed or focused, and leaves its
// value out of forms.
func (field *RootComponent) Disabled() *RootComponent {
	field.element.AddAttributeBool("data-disabled")
	field.native.AddAttributeBool("disabled")
	field.trigger.AddAttributeBool("disabled")
	return field
}

// Invalid marks the value as rejected, for styling and assistive
// technology.
func (field *RootComponent) Invalid() *RootComponent {
	field.element.AddAttributeBool("data-invalid")
	field.native.Aria("invalid", "true")
	field.trigger.Aria("invalid", "true")
	return field
}

// Required makes forms refuse to submit until a value is chosen.
func (field *RootComponent) Required() *RootComponent {
	field.element.AddAttributeBool("data-required")
	field.native.AddAttributeBool("required")
	field.trigger.Aria("required", "true")
	return field
}

// Variant sets the look of the field.
func (field *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(field.element, ui.KeyVariant, string(variant))
	return field
}

// Size sets the select's size.
func (field *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(field.element, ui.KeySize, string(size))
	return field
}

// Palette sets the colours of the chosen options and the focus ring.
func (field *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(field.element, palette)
	return field
}

// Element returns the select's element.
func (field *RootComponent) Element() *element.HtmlElement { return field.element }

// Component returns the select for utility styles.
func (field *RootComponent) Component() *components.Comp { return &components.Comp{El: field.element} }
