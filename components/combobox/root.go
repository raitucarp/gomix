package combobox

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a combobox: an optional label, the input with its
// buttons, the popover list of options and the hidden input that submits
// the chosen value.
type RootComponent struct {
	element      *element.HtmlElement
	control      *element.HtmlElement
	input        *element.HtmlElement
	content      *element.HtmlElement
	list         *element.HtmlElement
	itemsHolder  *element.HtmlElement
	empty        *element.HtmlElement
	hiddenInputs *element.HtmlElement
	name         string
	identifier   element.ElementIdentifier
	disabled     bool
	items        []*ItemComponent
	options      engineOptions
}

// Root renders a combobox of items and groups of items. name is the field
// name forms submit the chosen value under; it also gives the combobox's
// elements their ids, so it must be unique on the page.
func Root(name string, entries ...Entry) *RootComponent {
	combobox := &RootComponent{
		element:      element.Div().Element(),
		control:      element.Div().Element(),
		input:        element.Input().Type(element.TextInputType).Element(),
		content:      element.Div().Element(),
		list:         element.Div().Element(),
		itemsHolder:  element.Div().Element(),
		empty:        element.Div(element.Translation(messages.Messages.NoResults())).Element(),
		hiddenInputs: element.Div().Element(),
		name:         name,
		identifier:   identifier(name),
	}
	recipe.Part(combobox.element, ui.RootPart)
	recipe.Part(combobox.control, partControl)
	recipe.Part(combobox.input, partInput)
	recipe.Part(combobox.content, partContent)
	recipe.Part(combobox.list, partList)
	recipe.Part(combobox.itemsHolder, partItems)
	recipe.Part(combobox.empty, partEmpty)
	recipe.Part(combobox.hiddenInputs, partHiddenInputs)

	id := combobox.identifier
	combobox.input.Id(id)
	combobox.input.Role("combobox")
	combobox.input.AddAttribute("autocomplete", "off")
	combobox.input.Aria("autocomplete", "list")
	combobox.input.Aria("expanded", "false")
	combobox.input.Aria("controls", string(id+"-list"))
	inputBinding.Bind(combobox.input)

	clear := element.Button(glyph.Render(ui.GlyphClose)).Type(element.ButtonTypeButton).Element()
	recipe.Part(clear, partClearTrigger)
	clear.AriaTranslation("label", messages.Messages.Clear())
	clear.TabIndex(-1)
	clear.AddAttributeBool("hidden")
	clearTriggerBinding.Bind(clear)

	trigger := element.Button(glyph.Render(ui.GlyphChevronDown)).Type(element.ButtonTypeButton).Element()
	recipe.Part(trigger, partTrigger)
	trigger.AriaTranslation("label", messages.Messages.ShowSuggestions())
	trigger.Aria("expanded", "false")
	trigger.Aria("controls", string(id+"-list"))
	trigger.TabIndex(-1)
	triggerBinding.Bind(trigger)
	combobox.control.Children(combobox.input, clear, trigger)

	combobox.content.AddAttribute("popover", "manual")
	contentBinding.Bind(combobox.content)
	combobox.list.Id(id.Part("list"))
	combobox.list.Role("listbox")
	combobox.itemsHolder.Id(id.Part("items"))
	combobox.empty.Role("status")
	combobox.empty.AddAttributeBool("hidden")
	emptyBinding.Bind(combobox.empty)

	groups := 0
	for _, entry := range entries {
		if group, isGroup := entry.(*ItemGroupComponent); isGroup {
			heading := id.Numbered("group", groups)
			group.label.Id(heading)
			group.element.Aria("labelledby", string(heading))
			groups++
		}
		combobox.itemsHolder.Children(entry.Element())
		combobox.items = append(combobox.items, entry.items()...)
	}
	for index, item := range combobox.items {
		item.element.Id(id.Numbered("option", index))
	}
	combobox.list.Children(combobox.itemsHolder)
	combobox.content.Children(combobox.list, combobox.empty)

	combobox.hiddenInputs.AddAttribute("data-name", name)
	combobox.hiddenInputs.Hidden()
	hiddenInputsBinding.Bind(combobox.hiddenInputs)

	combobox.element.Children(combobox.control, combobox.content, combobox.hiddenInputs)
	behavior.Anchor(combobox.control, combobox.content, id.Part("control"), behavior.BottomStart)
	combobox.update()
	return combobox
}

// update renders the chosen value, in the input, on the options and in the
// hidden input, and gives the root its behaviour with the current options.
func (combobox *RootComponent) update() {
	removeChildren(combobox.hiddenInputs)
	combobox.input.AddAttribute("value", "")
	for _, item := range combobox.items {
		chosen := combobox.options.Value != "" && item.value == combobox.options.Value
		item.render(chosen)
		if chosen {
			combobox.input.AddAttribute("value", item.label)
		}
		if chosen && !combobox.disabled {
			combobox.hiddenInputs.Children(element.Input().Type(element.HiddenInputType).Name(combobox.name).Value(item.value))
		}
	}
	comboboxData.Attach(combobox.element, combobox.options)
}

// Label shows a label above the input and names the input and the list
// with it.
func (combobox *RootComponent) Label(text string) *RootComponent {
	label := element.Label(element.Text(text)).For(combobox.identifier).Element()
	recipe.Part(label, partLabel)
	label.Id(combobox.identifier.Part("label"))
	combobox.list.Aria("labelledby", string(combobox.identifier+"-label"))
	combobox.element.GetNode().InsertBefore(label.GetNode(), combobox.control.GetNode())
	return combobox
}

// Placeholder is shown in the empty input.
func (combobox *RootComponent) Placeholder(text string) *RootComponent {
	combobox.input.AddAttribute("placeholder", text)
	return combobox
}

// DefaultValue chooses the option with value when the page loads; its
// label fills the input.
func (combobox *RootComponent) DefaultValue(value string) *RootComponent {
	combobox.options.Value = value
	combobox.update()
	return combobox
}

// Empty sets the message shown when no option matches the typed text.
func (combobox *RootComponent) Empty(message string) *RootComponent {
	removeChildren(combobox.empty)
	combobox.empty.Children(element.Text(message))
	return combobox
}

// Filter sets how typed text matches the options; FilterContains when not
// set.
func (combobox *RootComponent) Filter(filter Filter) *RootComponent {
	combobox.options.Filter = filter
	combobox.update()
	return combobox
}

// Creatable offers the typed text as a new value when no option has it as
// its label, in an option reading prompt followed by the text, such as
// Creatable("Add tag"). Choosing it submits the text and dispatches a
// gomix-create event from the combobox, with the value in its detail.
func (combobox *RootComponent) Creatable(prompt string) *RootComponent {
	text := element.Span().Element()
	createTextBinding.Bind(text)
	create := element.Div(
		glyph.Render(ui.GlyphPlus),
		element.Span(element.Text(prompt+" “"), text, element.Text("”")),
	).Element()
	recipe.Part(create, partCreate)
	create.Id(combobox.identifier.Part("create"))
	create.Role("option")
	create.AddAttribute("data-option", "")
	create.AddAttribute("data-create", "")
	create.AddAttribute("data-value", "")
	create.Aria("selected", "false")
	create.AddAttributeBool("hidden")
	optionBinding.Bind(create)
	createBinding.Bind(create)
	combobox.list.Children(create)
	combobox.options.Creatable = true
	combobox.update()
	return combobox
}

// Remote fetches the options from the server as the user types, through
// htmx, instead of filtering the listed ones. It only sets attributes: the
// input requests the address with the typed text, and the answer replaces
// the options.
func (combobox *RootComponent) Remote(source RemoteOptions) *RootComponent {
	combobox.input.AddAttribute("name", source.parameter())
	combobox.input.AddAttribute("hx-get", source.Address)
	combobox.input.AddAttribute("hx-trigger", source.trigger())
	combobox.input.AddAttribute("hx-target", string("#"+combobox.identifier+"-items"))
	combobox.input.AddAttribute("hx-swap", "innerHTML")
	combobox.options.Remote = true
	combobox.update()
	return combobox
}

// OpenOnClick opens the list when the input is clicked, not only when the
// user types or presses an arrow key.
func (combobox *RootComponent) OpenOnClick() *RootComponent {
	combobox.options.OpenOnClick = true
	combobox.update()
	return combobox
}

// Loop makes the arrow keys wrap from the last option to the first.
func (combobox *RootComponent) Loop() *RootComponent {
	combobox.options.Loop = true
	combobox.update()
	return combobox
}

// Placement sets where the list opens, relative to the input.
func (combobox *RootComponent) Placement(placement behavior.Placement) *RootComponent {
	behavior.Anchor(combobox.control, combobox.content, combobox.identifier.Part("control"), placement)
	return combobox
}

// Disabled keeps the combobox from being changed or focused, and leaves
// its value out of forms.
func (combobox *RootComponent) Disabled() *RootComponent {
	combobox.element.AddAttributeBool("data-disabled")
	combobox.input.AddAttributeBool("disabled")
	combobox.disabled = true
	combobox.update()
	return combobox
}

// Invalid marks the value as rejected, for styling and assistive
// technology.
func (combobox *RootComponent) Invalid() *RootComponent {
	combobox.element.AddAttributeBool("data-invalid")
	combobox.input.Aria("invalid", "true")
	return combobox
}

// Required makes forms refuse to submit while the input is empty.
func (combobox *RootComponent) Required() *RootComponent {
	combobox.element.AddAttributeBool("data-required")
	combobox.input.AddAttributeBool("required")
	return combobox
}

// Variant sets the look of the input.
func (combobox *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(combobox.element, ui.KeyVariant, string(variant))
	return combobox
}

// Size sets the combobox's size.
func (combobox *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(combobox.element, ui.KeySize, string(size))
	return combobox
}

// Palette sets the colours of the chosen option and the focus ring.
func (combobox *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(combobox.element, palette)
	return combobox
}

// Element returns the combobox's element.
func (combobox *RootComponent) Element() *element.HtmlElement { return combobox.element }

// Component returns the combobox for utility styles.
func (combobox *RootComponent) Component() *components.Comp {
	return &components.Comp{El: combobox.element}
}
