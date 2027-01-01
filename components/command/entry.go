package command

import "github.com/raitucarp/gomix/components"

// Entry is what a command palette lists: an Item, an ItemGroup or a
// Separator.
type Entry interface {
	components.IsComponent
	// items returns the commands the entry holds.
	items() []*ItemComponent
}

func (item *ItemComponent) items() []*ItemComponent { return []*ItemComponent{item} }

func (group *ItemGroupComponent) items() []*ItemComponent { return group.entries }

func (separator *SeparatorComponent) items() []*ItemComponent { return nil }
