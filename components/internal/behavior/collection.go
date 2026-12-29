package behavior

import (
	"github.com/raitucarp/gomix/addons/alpinejs"
	"github.com/raitucarp/gomix/element"
)

// CollectionOptions configure Collection.
type CollectionOptions struct {
	// Multiple allows more than one selected value.
	Multiple bool `json:"multiple,omitempty"`
	// Value is the initially selected value; with Multiple, the values.
	Value []string `json:"value,omitempty"`
}

// collectionOptions is the options object gomixCollection takes.
type collectionOptions struct {
	Multiple bool `json:"multiple,omitempty"`
	Value    any  `json:"value,omitempty"`
}

// Collection gives root a selection model, exposed to its children as
// value, isSelected, select, deselect, toggle and clear. root takes the
// behaviour's x-data.
func Collection(root *element.HtmlElement, o CollectionOptions) {
	options := collectionOptions{Multiple: o.Multiple}
	switch {
	case o.Multiple:
		options.Value = o.Value
	case len(o.Value) > 0:
		options.Value = o.Value[0]
	}
	alpinejs.Alpine(root).Data(collectionData.with(options))
}

// CollectionItem makes item toggle value when clicked and reflect whether
// it is selected in aria-selected and data-selected.
func CollectionItem(item *element.HtmlElement, value string) {
	item.AddAttribute("data-value", value)
	alpinejs.Alpine(item).BindObject(string(itemBinding))
}
