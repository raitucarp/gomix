package listbox

// Entry is what a listbox lists: an Item or an ItemGroup.
type Entry interface {
	IsComponent
	// items returns the options the entry holds.
	items() []*ItemComponent
}

// items returns the item itself.
func (item *ItemComponent) items() []*ItemComponent { return []*ItemComponent{item} }

// items returns the group's items.
func (group *ItemGroupComponent) items() []*ItemComponent { return group.entries }
