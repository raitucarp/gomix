package command

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
	"strconv"
)

// RootComponent is a command palette: the search input over the list of
// commands and the message shown when nothing matches.
type RootComponent struct {
	element    *element.HtmlElement
	input      *element.HtmlElement
	list       *element.HtmlElement
	empty      *element.HtmlElement
	identifier string
	options    engineOptions
}

// Root renders a command palette of commands, groups of commands and
// separators. name gives the palette's elements their ids, so it must be
// unique on the page.
func Root(name string, entries ...Entry) *RootComponent {
	palette := &RootComponent{
		element:    element.Div().Element(),
		input:      element.Input().Type(element.SearchInputType).Element(),
		list:       element.Div().Element(),
		empty:      element.Div(element.Translation(messages.Messages.NoResults())).Element(),
		identifier: identifier(name),
		options:    engineOptions{Loop: true},
	}
	recipe.Part(palette.element, ui.RootPart)
	rootBinding.Bind(palette.element)
	id := palette.identifier

	control := element.Div().Element()
	recipe.Part(control, partControl)
	icon := glyph.Render(ui.GlyphSearch)
	recipe.Part(icon, partInputIcon)
	recipe.Part(palette.input, partInput)
	palette.input.Id(element.ElementIdentifier(id + "-input"))
	palette.input.RoleCombobox()
	palette.input.AddAttribute("autocomplete", "off")
	palette.input.AddAttribute("spellcheck", "false")
	palette.input.AriaAutoCompleteList()
	palette.input.AriaExpanded(true)
	palette.input.AriaControls(element.ElementIdentifier(id + "-list"))
	palette.input.AriaLabelTranslation(messages.Messages.SearchCommands())
	inputBinding.Bind(palette.input)
	control.Children(icon, palette.input)

	recipe.Part(palette.list, partList)
	palette.list.Id(element.ElementIdentifier(id + "-list"))
	palette.list.RoleListBox()
	palette.list.AriaLabelTranslation(messages.Messages.Commands())

	groups, commands := 0, 0
	for _, entry := range entries {
		if group, isGroup := entry.(*ItemGroupComponent); isGroup {
			heading := id + "-group-" + strconv.Itoa(groups)
			group.label.Id(element.ElementIdentifier(heading))
			group.element.AriaLabelledBy(element.ElementIdentifier(heading))
			groups++
		}
		for _, item := range entry.items() {
			item.element.Id(element.ElementIdentifier(id + "-option-" + strconv.Itoa(commands)))
			commands++
		}
		palette.list.Children(entry.Element())
	}

	recipe.Part(palette.empty, partEmpty)
	palette.empty.RoleStatus()
	palette.empty.AddAttributeBool("hidden")
	emptyBinding.Bind(palette.empty)

	palette.element.Children(control, palette.list, palette.empty)
	palette.update()
	return palette
}

// update gives the root its behaviour with the current options.
func (palette *RootComponent) update() {
	commandData.Attach(palette.element, palette.options)
}

// Placeholder is shown in the empty input.
func (palette *RootComponent) Placeholder(text string) *RootComponent {
	palette.input.AddAttribute("placeholder", text)
	return palette
}

// Label names the input for assistive technology; "Search commands" when
// not set.
func (palette *RootComponent) Label(text string) *RootComponent {
	palette.input.AriaLabel(text)
	return palette
}

// PlaceholderTranslation is shown in the empty input, said in the page's
// language.
func (palette *RootComponent) PlaceholderTranslation(phrase i18n.Phrase) *RootComponent {
	palette.input.AttributeTranslation("placeholder", phrase)
	return palette
}

// LabelTranslation names the input for assistive technology, said in the
// page's language.
func (palette *RootComponent) LabelTranslation(phrase i18n.Phrase) *RootComponent {
	palette.input.AriaLabelTranslation(phrase)
	return palette
}

// EmptyTranslation sets the message shown when no command matches the
// typed text, said in the page's language.
func (palette *RootComponent) EmptyTranslation(phrase i18n.Phrase) *RootComponent {
	removeChildren(palette.empty)
	palette.empty.Children(element.Translation(phrase))
	return palette
}

// Empty sets the message shown when no command matches the typed text.
func (palette *RootComponent) Empty(message string) *RootComponent {
	removeChildren(palette.empty)
	palette.empty.Children(element.Text(message))
	return palette
}

// Filter sets how typed text matches the commands; FilterWords when not
// set.
func (palette *RootComponent) Filter(filter Filter) *RootComponent {
	palette.options.Filter = filter
	palette.update()
	return palette
}

// NoLoop stops the arrow keys at the first and last commands instead of
// wrapping around.
func (palette *RootComponent) NoLoop() *RootComponent {
	palette.options.Loop = false
	palette.update()
	return palette
}

// Variant sets the look of the palette.
func (palette *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(palette.element, ui.KeyVariant, string(variant))
	return palette
}

// Size sets the palette's size.
func (palette *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(palette.element, ui.KeySize, string(size))
	return palette
}

// Palette sets the colours of the focus ring.
func (palette *RootComponent) Palette(colours ui.Palette) *RootComponent {
	ui.SetPalette(palette.element, colours)
	return palette
}

// Element returns the palette's element.
func (palette *RootComponent) Element() *element.HtmlElement { return palette.element }

// Component returns the palette for utility styles.
func (palette *RootComponent) Component() *components.Comp {
	return &components.Comp{El: palette.element}
}
