package treeview

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"slices"
)

// RootComponent is a tree view: an optional label, the tree and the
// hidden inputs that submit the selected or checked items.
type RootComponent struct {
	element      *element.HtmlElement
	tree         *element.HtmlElement
	hiddenInputs *element.HtmlElement
	name         string
	identifier   string
	items        []*ItemComponent
	options      engineOptions
}

// Root renders a tree of items. name is the field name forms submit the
// selected, or checked, values under; it also gives the tree's elements
// their ids, so it must be unique on the page.
func Root(name string, items ...*ItemComponent) *RootComponent {
	view := &RootComponent{
		element:      element.Div().Element(),
		tree:         element.Ul().Element(),
		hiddenInputs: element.Div().Element(),
		name:         name,
		identifier:   identifier(name),
		items:        items,
	}
	recipe.Part(view.element, ui.RootPart)
	recipe.Part(view.tree, partTree)
	recipe.Part(view.hiddenInputs, partHiddenInputs)
	view.tree.Id(element.ElementIdentifier(view.identifier))
	view.tree.RoleTree()
	treeBinding.Bind(view.tree)
	for _, item := range items {
		view.tree.Children(item.element)
	}
	position(items, 1)

	view.hiddenInputs.AddAttribute("data-name", name)
	view.hiddenInputs.Hidden()
	hiddenInputsBinding.Bind(view.hiddenInputs)
	view.element.Children(view.tree, view.hiddenInputs)
	view.update()
	return view
}

// update renders the selection, the checked items and the open branches
// for the first paint, keeps one item in the tab order, and gives the root
// its behaviour with the current options.
func (view *RootComponent) update() {
	checked := map[string]bool{}
	for _, value := range view.options.Checked {
		checked[value] = true
	}
	var focusable *ItemComponent
	for _, item := range view.visible(view.items) {
		if focusable == nil && (slices.Contains(view.options.Value, item.value) || checked[item.value]) {
			focusable = item
		}
	}
	if focusable == nil && len(view.items) > 0 {
		focusable = view.items[0]
	}

	removeChildren(view.hiddenInputs)
	for _, item := range flatten(view.items) {
		item.element.TabIndex(-1)
		if item == focusable {
			item.element.TabIndex(0)
		}
		selected := !view.options.Checkboxes && slices.Contains(view.options.Value, item.value)
		item.element.RemoveAttribute("aria-selected")
		item.element.RemoveAttribute("aria-checked")
		item.row.RemoveAttribute("data-selected")
		if view.options.Checkboxes {
			state := checkState(item, checked)
			switch state {
			case statePartlyChecked:
				item.element.AriaCheckedMixed()
			case stateChecked:
				item.element.AriaChecked()
			default:
				item.element.AriaNotChecked()
			}
			item.checkbox.AddAttribute("data-state", string(state))
		} else if selected {
			item.element.AriaSelected()
		} else {
			item.element.AriaNotSelected()
		}
		if selected {
			item.row.AddAttributeBool("data-selected")
		}
		if (selected || (view.options.Checkboxes && checked[item.value] && len(item.children) == 0)) && !item.disabled {
			view.hiddenInputs.Children(element.Input().TypeHidden().Name(view.name).Value(item.value))
		}
		if item.group != nil {
			open := slices.Contains(view.options.Expanded, item.value)
			state := map[bool]string{true: "open", false: "closed"}[open]
			if open {
				item.element.AriaExpanded()
			} else {
				item.element.AriaNotExpanded()
			}
			item.row.AddAttribute("data-state", state)
			item.indicator.AddAttribute("data-state", state)
			item.group.RemoveAttribute("hidden")
			if !open {
				item.group.AddAttributeBool("hidden")
			}
		}
	}
	treeViewData.Attach(view.element, view.options)
}

// visible lists the items not inside a closed branch, in order.
func (view *RootComponent) visible(items []*ItemComponent) []*ItemComponent {
	var shown []*ItemComponent
	for _, item := range items {
		shown = append(shown, item)
		if slices.Contains(view.options.Expanded, item.value) {
			shown = append(shown, view.visible(item.children)...)
		}
	}
	return shown
}

// Label names the tree with a heading above it.
func (view *RootComponent) Label(text string) *RootComponent {
	label := element.Div(element.Text(text)).Element()
	recipe.Part(label, partLabel)
	label.Id(element.ElementIdentifier(view.identifier + "-label"))
	view.tree.AriaLabelledBy(element.ElementIdentifier(view.identifier + "-label"))
	view.element.GetNode().InsertBefore(label.GetNode(), view.tree.GetNode())
	return view
}

// DefaultExpanded opens the branches with these values when the page
// loads.
func (view *RootComponent) DefaultExpanded(values ...string) *RootComponent {
	view.options.Expanded = values
	view.update()
	return view
}

// ExpandAll opens every branch when the page loads.
func (view *RootComponent) ExpandAll() *RootComponent {
	var values []string
	for _, item := range flatten(view.items) {
		if item.group != nil {
			values = append(values, item.value)
		}
	}
	return view.DefaultExpanded(values...)
}

// DefaultValue selects the items with these values when the page loads.
func (view *RootComponent) DefaultValue(values ...string) *RootComponent {
	view.options.Value = values
	view.update()
	return view
}

// Multiple lets the user select several items: Space, Shift with the
// arrow keys, Control or Command with a click, and Control+A add to the
// selection.
func (view *RootComponent) Multiple() *RootComponent {
	view.options.Multiple = true
	view.tree.AriaMultiselectable()
	view.update()
	return view
}

// Checkboxes puts a checkbox on every item. Checking a branch checks every
// item inside it, and a branch shows as partly checked when only some are.
// Forms submit the checked items without children.
func (view *RootComponent) Checkboxes() *RootComponent {
	for _, item := range view.items {
		item.addCheckbox()
	}
	view.options.Checkboxes = true
	view.update()
	return view
}

// DefaultChecked checks the items with these values when the page loads;
// checking a branch checks every item inside it.
func (view *RootComponent) DefaultChecked(values ...string) *RootComponent {
	var checked []string
	for _, item := range flatten(view.items) {
		if slices.Contains(values, item.value) {
			for _, leaf := range item.leaves() {
				if !slices.Contains(checked, leaf.value) {
					checked = append(checked, leaf.value)
				}
			}
		}
	}
	view.options.Checked = checked
	view.update()
	return view
}

// Variant sets the look of the selected item.
func (view *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(view.element, ui.KeyVariant, string(variant))
	return view
}

// Size sets the tree's size.
func (view *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(view.element, ui.KeySize, string(size))
	return view
}

// Palette sets the colours of the selected item, the checkboxes and the
// focus ring.
func (view *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(view.element, palette)
	return view
}

// Element returns the tree view's element.
func (view *RootComponent) Element() *element.HtmlElement { return view.element }

// Component returns the tree view for utility styles.
func (view *RootComponent) Component() *components.Comp { return &components.Comp{El: view.element} }
