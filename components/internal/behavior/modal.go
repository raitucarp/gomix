package behavior

import (
	"github.com/raitucarp/gomix/addons/alpinejs"
	"github.com/raitucarp/gomix/element"
)

// ModalOptions configure Modal.
type ModalOptions struct {
	// NoLightDismiss keeps the dialog open when the user clicks outside it;
	// Escape still closes it.
	NoLightDismiss bool
	// AllowScroll lets the page behind the open dialog scroll.
	AllowScroll bool
	// DefaultOpen opens the dialog as soon as the page loads.
	DefaultOpen bool
}

// modalOptions is the options object gomixModal takes.
type modalOptions struct {
	LightDismiss  bool `json:"lightDismiss"`
	PreventScroll bool `json:"preventScroll"`
	Open          bool `json:"open,omitempty"`
}

// Modal gives a dialog element what showModal leaves out. Clicking the
// backdrop closes it: the closedby attribute asks the browser to, and the
// behaviour does where closedby is unsupported or where the dialog fills
// the viewport. The page behind it stops scrolling while it is open, and
// it can open on load. dialog takes the behaviour's x-data.
func Modal(dialog *element.HtmlElement, options ModalOptions) {
	if options.NoLightDismiss {
		dialog.AddAttribute("closedby", "closerequest")
	} else {
		dialog.AddAttribute("closedby", "any")
	}
	alpinejs.Alpine(dialog).Data(modalData.with(modalOptions{
		LightDismiss:  !options.NoLightDismiss,
		PreventScroll: !options.AllowScroll,
		Open:          options.DefaultOpen,
	}))
}
