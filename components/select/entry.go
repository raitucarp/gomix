package selectbox

// Entry is what a select lists: an Item or an ItemGroup.
type Entry interface {
	IsComponent
	// native returns the entry's element in the native select.
	native() *HtmlElement
	// items returns the options the entry holds.
	items() []*ItemComponent
}

func (item *ItemComponent) native() *HtmlElement { return item.option }

func (item *ItemComponent) items() []*ItemComponent { return []*ItemComponent{item} }

func (group *ItemGroupComponent) native() *HtmlElement { return group.optgroup }

func (group *ItemGroupComponent) items() []*ItemComponent { return group.entries }
