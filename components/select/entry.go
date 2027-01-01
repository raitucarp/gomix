package selectbox

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// Entry is what a select lists: an Item or an ItemGroup.
type Entry interface {
	components.IsComponent
	// native returns the entry's element in the native select.
	native() *element.HtmlElement
	// items returns the options the entry holds.
	items() []*ItemComponent
}

func (item *ItemComponent) native() *element.HtmlElement { return item.option }

func (item *ItemComponent) items() []*ItemComponent { return []*ItemComponent{item} }

func (group *ItemGroupComponent) native() *element.HtmlElement { return group.optgroup }

func (group *ItemGroupComponent) items() []*ItemComponent { return group.entries }
