package listbox

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
	"slices"
	"strconv"
)

// RootComponent is a listbox: an optional label, the list of options and
// the hidden inputs that submit the selection.
type RootComponent struct {
	element      *element.HtmlElement
	content      *element.HtmlElement
	hiddenInputs *element.HtmlElement
	name         string
	identifier   string
	items        []*ItemComponent
	defaults     []string
	options      engineOptions
}

// Root renders a listbox of items and groups of items. name is the field
// name forms submit the selection under, one hidden input per selected
// value; it also gives the listbox's elements their ids, so it must be
// unique on the page. One option is selected at a time unless Multiple is
// set.
func Root(name string, entries ...Entry) *RootComponent {
	var items []*ItemComponent
	for _, entry := range entries {
		items = append(items, entry.items()...)
	}
	listbox := &RootComponent{
		element:      element.Div().Element(),
		content:      element.Div().Element(),
		hiddenInputs: element.Div().Element(),
		name:         name,
		identifier:   identifier(name),
		items:        items,
	}
	recipe.Part(listbox.element, ui.RootPart)
	recipe.Part(listbox.content, partContent)
	listbox.content.Id(element.ElementIdentifier(listbox.identifier + "-content"))
	listbox.content.Role("listbox")
	listbox.content.TabIndex(0)
	listBinding.Bind(listbox.content)

	groups := 0
	for _, entry := range entries {
		if group, isGroup := entry.(*ItemGroupComponent); isGroup {
			group.name(listbox.identifier, groups)
			groups++
		}
		listbox.content.Children(entry.Element())
	}
	for index, item := range items {
		item.element.Id(element.ElementIdentifier(listbox.identifier + "-option-" + strconv.Itoa(index)))
	}

	recipe.Part(listbox.hiddenInputs, partHiddenInputs)
	listbox.hiddenInputs.AddAttribute("data-name", name)
	listbox.hiddenInputs.Hidden()
	hiddenInputsBinding.Bind(listbox.hiddenInputs)
	listbox.element.Children(listbox.content, listbox.hiddenInputs)
	listbox.update()
	return listbox
}

// update renders the selection, on the options and in the hidden inputs,
// and gives the root the option engine with the current options.
func (listbox *RootComponent) update() {
	selected := listbox.selection()
	removeChildren(listbox.hiddenInputs)
	for _, item := range listbox.items {
		isSelected := slices.Contains(selected, item.value)
		item.render(isSelected)
		if isSelected {
			listbox.hiddenInputs.Children(element.Input().Type(element.HiddenInputType).Name(listbox.name).Value(item.value))
		}
	}
	listbox.options.Value = nil
	if listbox.options.Multiple {
		listbox.options.Value = selected
	} else if len(selected) > 0 {
		listbox.options.Value = selected[0]
	}
	listboxData.Attach(listbox.element, listbox.options)
}

// selection is the values selected when the page loads.
func (listbox *RootComponent) selection() []string {
	if !listbox.options.Multiple && len(listbox.defaults) > 1 {
		return listbox.defaults[:1]
	}
	return listbox.defaults
}

// Label shows a label above the list and names the list with it.
func (listbox *RootComponent) Label(text string) *RootComponent {
	label := element.Span(element.Text(text)).Element()
	recipe.Part(label, partLabel)
	label.Id(element.ElementIdentifier(listbox.identifier + "-label"))
	listbox.content.Aria("labelledby", listbox.identifier+"-label")
	listbox.element.GetNode().InsertBefore(label.GetNode(), listbox.content.GetNode())
	return listbox
}

// DefaultValue selects the options with the given values when the page
// loads; a single-selection listbox takes the first.
func (listbox *RootComponent) DefaultValue(values ...string) *RootComponent {
	listbox.defaults = values
	listbox.update()
	return listbox
}

// Multiple lets the user select several options.
func (listbox *RootComponent) Multiple() *RootComponent {
	listbox.options.Multiple = true
	listbox.content.Aria("multiselectable", "true")
	listbox.update()
	return listbox
}

// Deselectable lets the user clear a single selection by choosing the
// selected option again.
func (listbox *RootComponent) Deselectable() *RootComponent {
	listbox.options.Deselectable = true
	listbox.update()
	return listbox
}

// Horizontal lays the options out in a row, moved through with the left
// and right arrow keys.
func (listbox *RootComponent) Horizontal() *RootComponent {
	listbox.options.Orientation = string(ui.OrientationHorizontal)
	listbox.content.Aria("orientation", string(ui.OrientationHorizontal))
	recipe.Set(listbox.element, ui.KeyOrientation, string(ui.OrientationHorizontal))
	listbox.update()
	return listbox
}

// Columns lays the options out in a grid of columns; the up and down
// arrow keys then move a whole row.
func (listbox *RootComponent) Columns(columns int) *RootComponent {
	listbox.options.Columns = columns
	listbox.content.AddAttribute("data-layout", "grid")
	listbox.content.Style(styles.GridCols(columns))
	listbox.update()
	return listbox
}

// Loop makes the arrow keys wrap from the last option to the first.
func (listbox *RootComponent) Loop() *RootComponent {
	listbox.options.Loop = true
	listbox.update()
	return listbox
}

// Disabled dims the listbox and keeps it out of the focus order.
func (listbox *RootComponent) Disabled() *RootComponent {
	listbox.element.AddAttributeBool("data-disabled")
	listbox.content.Aria("disabled", "true")
	listbox.content.TabIndex(-1)
	for _, item := range listbox.items {
		item.Disabled()
	}
	return listbox
}

// Variant sets the listbox's look.
func (listbox *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(listbox.element, ui.KeyVariant, string(variant))
	return listbox
}

// Size sets the listbox's size.
func (listbox *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(listbox.element, ui.KeySize, string(size))
	return listbox
}

// Palette sets the colours of the selected options and the focus ring.
func (listbox *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(listbox.element, palette)
	return listbox
}

// Element returns the listbox's element.
func (listbox *RootComponent) Element() *element.HtmlElement { return listbox.element }

// Component returns the listbox for utility styles.
func (listbox *RootComponent) Component() *components.Comp {
	return &components.Comp{El: listbox.element}
}
