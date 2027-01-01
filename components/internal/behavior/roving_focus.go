package behavior

import (
	"github.com/raitucarp/gomix/addons/alpinejs"
	"github.com/raitucarp/gomix/element"
)

// RovingOptions configure RovingFocus.
type RovingOptions struct {
	// Orientation limits the arrow keys to one axis; empty allows both.
	Orientation Orientation
	// NoLoop stops the arrow keys at the first and last item.
	NoLoop bool
	// NoTypeahead turns off moving to an item by typing its label.
	NoTypeahead bool
}

// Orientation is the axis a focus group's arrow keys move along, the one
// aria-orientation announces.
type Orientation = element.AriaOrientation

const (
	Horizontal = element.AriaOrientationHorizontal
	Vertical   = element.AriaOrientationVertical
)

// rovingOptions is the options object gomixRovingFocus takes.
type rovingOptions struct {
	Orientation Orientation `json:"orientation,omitempty"`
	Loop        bool        `json:"loop"`
	Typeahead   bool        `json:"typeahead"`
}

// RovingFocus makes group a focus group (Open UI focusgroup) over the items
// marked with RovingItem: one Tab stop, arrow keys between items, Home and
// End, and typeahead. group takes the behaviour's x-data.
func RovingFocus(group *element.HtmlElement, o RovingOptions) {
	group.AddAttribute("data-roving-group", "")
	alpinejs.Alpine(group).
		Data(rovingFocusData.with(rovingOptions{Orientation: o.Orientation, Loop: !o.NoLoop, Typeahead: !o.NoTypeahead})).
		BindObject(string(groupBinding))
}

// RovingItem marks item as an item of the focus group around it.
func RovingItem(item *element.HtmlElement) {
	item.AddAttribute("data-roving-item", "")
}
