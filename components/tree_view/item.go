package treeview

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// ItemComponent is one item of a tree: a leaf, or a branch holding other
// items.
type ItemComponent struct {
	value     string
	element   *element.HtmlElement
	row       *element.HtmlElement
	indicator *element.HtmlElement
	text      *element.HtmlElement
	group     *element.HtmlElement
	checkbox  *element.HtmlElement
	children  []*ItemComponent
	disabled  bool
}

// Item renders an item. value identifies it in the selection and in forms;
// label is what it shows and what typing finds. Items given as children
// make it a branch, which opens to show them.
func Item(value string, label string, children ...*ItemComponent) *ItemComponent {
	theElement := element.Li().Element()
	recipe.Part(theElement, partItem)
	theElement.Role("treeitem")
	theElement.AddAttribute("data-value", value)
	theElement.AddAttribute("data-label", label)
	itemBinding.Bind(theElement)

	row := element.Div().Element()
	recipe.Part(row, partItemRow)
	rowBinding.Bind(row)
	indicator := glyph.Render(ui.GlyphChevronRight)
	recipe.Part(indicator, partBranchIndicator)
	text := element.Span(element.Text(label)).Element()
	recipe.Part(text, partItemText)
	row.Children(indicator, text)
	theElement.Children(row)

	item := &ItemComponent{value: value, element: theElement, row: row, indicator: indicator, text: text, children: children}
	if len(children) == 0 {
		indicator.AddAttribute("data-leaf", "")
		return item
	}
	theElement.AddAttribute("data-branch", "")
	branchIndicatorBinding.Bind(indicator)
	item.group = element.Ul().Element()
	recipe.Part(item.group, partBranchContent)
	item.group.Role("group")
	groupBinding.Bind(item.group)
	for _, child := range children {
		item.group.Children(child.element)
	}
	theElement.Children(item.group)
	return item
}

// Icon shows an icon before the label, such as a folder or a file.
func (item *ItemComponent) Icon(icon components.IsComponent) *ItemComponent {
	holder := element.Span(icon.Element()).Element()
	recipe.Part(holder, partItemIcon)
	holder.Aria("hidden", "true")
	item.row.GetNode().InsertBefore(holder.GetNode(), item.text.GetNode())
	return item
}

// Disabled shows the item but keeps it from being selected or checked. It
// can still be focused, and a disabled branch still opens.
func (item *ItemComponent) Disabled() *ItemComponent {
	item.element.Aria("disabled", "true")
	item.row.AddAttributeBool("data-disabled")
	item.disabled = true
	return item
}

// addCheckbox puts a checkbox before the item's label and its children's.
func (item *ItemComponent) addCheckbox() {
	if item.checkbox == nil {
		check := glyph.Render(ui.GlyphCheck)
		recipe.Part(check, partItemCheckboxCheck)
		minus := glyph.Render(ui.GlyphMinus)
		recipe.Part(minus, partItemCheckboxMinus)
		item.checkbox = element.Span(check, minus).Element()
		recipe.Part(item.checkbox, partItemCheckbox)
		item.checkbox.Aria("hidden", "true")
		checkboxBinding.Bind(item.checkbox)
		item.row.GetNode().InsertBefore(item.checkbox.GetNode(), item.indicator.GetNode().NextSibling)
	}
	for _, child := range item.children {
		child.addCheckbox()
	}
}

// leaves are the enabled items without children under the item, or the
// item itself when it is one.
func (item *ItemComponent) leaves() []*ItemComponent {
	if len(item.children) == 0 {
		if item.disabled {
			return nil
		}
		return []*ItemComponent{item}
	}
	var leaves []*ItemComponent
	for _, child := range item.children {
		leaves = append(leaves, child.leaves()...)
	}
	return leaves
}

// Element returns the item's element.
func (item *ItemComponent) Element() *element.HtmlElement { return item.element }
