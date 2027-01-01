package combobox

import "github.com/raitucarp/gomix/components"

// Entry is what a combobox lists: an Item or an ItemGroup.
type Entry interface {
	components.IsComponent
	// items returns the options the entry holds.
	items() []*ItemComponent
}

func (item *ItemComponent) items() []*ItemComponent { return []*ItemComponent{item} }

func (group *ItemGroupComponent) items() []*ItemComponent { return group.entries }
