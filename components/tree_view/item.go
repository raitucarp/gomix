package treeview

// ItemComponent is one item of a tree: a leaf, or a branch holding other
// items.
type ItemComponent struct {
	value     string
	element   *HtmlElement
	row       *HtmlElement
	indicator *HtmlElement
	text      *HtmlElement
	group     *HtmlElement
	checkbox  *HtmlElement
	children  []*ItemComponent
	disabled  bool
}

// Item renders an item. value identifies it in the selection and in forms;
// label is what it shows and what typing finds. Items given as children
// make it a branch, which opens to show them.
func Item(value string, label string, children ...*ItemComponent) *ItemComponent {
	element := Li().Element()
	recipe.Part(element, partItem)
	element.Role("treeitem")
	element.AddAttribute("data-value", value)
	element.AddAttribute("data-label", label)
	itemBinding.Apply(element)

	row := Div().Element()
	recipe.Part(row, partItemRow)
	rowBinding.Apply(row)
	indicator := GlyphRender(GlyphChevronRight)
	recipe.Part(indicator, partBranchIndicator)
	text := Span(Text(label)).Element()
	recipe.Part(text, partItemText)
	row.Children(indicator, text)
	element.Children(row)

	item := &ItemComponent{value: value, element: element, row: row, indicator: indicator, text: text, children: children}
	if len(children) == 0 {
		indicator.AddAttribute("data-leaf", "")
		return item
	}
	element.AddAttribute("data-branch", "")
	branchIndicatorBinding.Apply(indicator)
	item.group = Ul().Element()
	recipe.Part(item.group, partBranchContent)
	item.group.Role("group")
	groupBinding.Apply(item.group)
	for _, child := range children {
		item.group.Children(child.element)
	}
	element.Children(item.group)
	return item
}

// Icon shows an icon before the label, such as a folder or a file.
func (item *ItemComponent) Icon(icon IsComponent) *ItemComponent {
	holder := Span(icon.Element()).Element()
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
		check := GlyphRender(GlyphCheck)
		recipe.Part(check, partItemCheckboxCheck)
		minus := GlyphRender(GlyphMinus)
		recipe.Part(minus, partItemCheckboxMinus)
		item.checkbox = Span(check, minus).Element()
		recipe.Part(item.checkbox, partItemCheckbox)
		item.checkbox.Aria("hidden", "true")
		checkboxBinding.Apply(item.checkbox)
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
func (item *ItemComponent) Element() *HtmlElement { return item.element }
