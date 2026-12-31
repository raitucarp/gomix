package command

import "strconv"

// RootComponent is a command palette: the search input over the list of
// commands and the message shown when nothing matches.
type RootComponent struct {
	element    *HtmlElement
	input      *HtmlElement
	list       *HtmlElement
	empty      *HtmlElement
	identifier string
	options    engineOptions
}

// Root renders a command palette of commands, groups of commands and
// separators. name gives the palette's elements their ids, so it must be
// unique on the page.
func Root(name string, entries ...Entry) *RootComponent {
	palette := &RootComponent{
		element:    Div().Element(),
		input:      Input().Type(SearchInputType).Element(),
		list:       Div().Element(),
		empty:      Div(Translation(Messages.NoResults())).Element(),
		identifier: identifier(name),
		options:    engineOptions{Loop: true},
	}
	recipe.Part(palette.element, RootPart)
	rootBinding.Bind(palette.element)
	id := palette.identifier

	control := Div().Element()
	recipe.Part(control, partControl)
	icon := GlyphRender(GlyphSearch)
	recipe.Part(icon, partInputIcon)
	recipe.Part(palette.input, partInput)
	palette.input.Id(id + "-input")
	palette.input.Role("combobox")
	palette.input.AddAttribute("autocomplete", "off")
	palette.input.AddAttribute("spellcheck", "false")
	palette.input.Aria("autocomplete", "list")
	palette.input.Aria("expanded", "true")
	palette.input.Aria("controls", id+"-list")
	palette.input.AriaTranslation("label", Messages.SearchCommands())
	inputBinding.Bind(palette.input)
	control.Children(icon, palette.input)

	recipe.Part(palette.list, partList)
	palette.list.Id(id + "-list")
	palette.list.Role("listbox")
	palette.list.AriaTranslation("label", Messages.Commands())

	groups, commands := 0, 0
	for _, entry := range entries {
		if group, isGroup := entry.(*ItemGroupComponent); isGroup {
			heading := id + "-group-" + strconv.Itoa(groups)
			group.label.Id(heading)
			group.element.Aria("labelledby", heading)
			groups++
		}
		for _, item := range entry.items() {
			item.element.Id(id + "-option-" + strconv.Itoa(commands))
			commands++
		}
		palette.list.Children(entry.Element())
	}

	recipe.Part(palette.empty, partEmpty)
	palette.empty.Role("status")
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
	palette.input.Aria("label", text)
	return palette
}

// Empty sets the message shown when no command matches the typed text.
func (palette *RootComponent) Empty(message string) *RootComponent {
	removeChildren(palette.empty)
	palette.empty.Children(Text(message))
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
	recipe.Set(palette.element, KeyVariant, string(variant))
	return palette
}

// Size sets the palette's size.
func (palette *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(palette.element, KeySize, string(size))
	return palette
}

// Palette sets the colours of the focus ring.
func (palette *RootComponent) Palette(colours Palette) *RootComponent {
	SetPalette(palette.element, colours)
	return palette
}

// Element returns the palette's element.
func (palette *RootComponent) Element() *HtmlElement { return palette.element }

// Component returns the palette for utility styles.
func (palette *RootComponent) Component() *Comp { return &Comp{El: palette.element} }
