package treeview

// position gives the items of one level their level, set size and
// position, which assistive technology announces, and walks into their
// children.
func position(items []*ItemComponent, level int) {
	for index, item := range items {
		item.element.AriaLevel(level)
		item.element.AriaSetSize(len(items))
		item.element.AriaPositionInSet(index + 1)
		position(item.children, level+1)
	}
}

// flatten lists items and their descendants in document order.
func flatten(items []*ItemComponent) []*ItemComponent {
	var all []*ItemComponent
	for _, item := range items {
		all = append(all, item)
		all = append(all, flatten(item.children)...)
	}
	return all
}
