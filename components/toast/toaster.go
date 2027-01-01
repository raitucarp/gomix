package toast

import (
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/element"
)

// ToasterComponent is the region of the page toasts appear in.
type ToasterComponent struct {
	element *element.HtmlElement
	options toasterOptions
}

// toasterOptions is the options object gomixToaster takes.
type toasterOptions struct {
	Max int `json:"max"`
}

// Toaster renders the region toasts appear in, at the bottom end of the
// page, holding toasts rendered by the server. A page needs one; toasts
// from triggers and client code go to the first.
func Toaster(toasts ...*RootComponent) *ToasterComponent {
	element := element.Section().Element()
	recipe.Part(element, partGroup)
	element.AriaTranslation("label", messages.Messages.Notifications())
	element.Aria("live", "polite")
	element.Aria("relevant", "additions text")
	element.TabIndex(-1)
	for _, toast := range toasts {
		element.Children(toast.element)
	}
	element.Children(template())

	toaster := &ToasterComponent{element: element, options: toasterOptions{Max: 5}}
	toasterBinding.Bind(element)
	return toaster.Placement(PlacementBottomEnd).Max(5)
}

// Placement sets where the toasts appear.
func (toaster *ToasterComponent) Placement(placement Placement) *ToasterComponent {
	toaster.element.AddAttribute("data-placement", string(placement))
	return toaster
}

// Max sets how many toasts show at once; the oldest leave to make room.
// It is 5 unless set.
func (toaster *ToasterComponent) Max(count int) *ToasterComponent {
	toaster.options.Max = max(count, 1)
	toasterData.Attach(toaster.element, toaster.options)
	return toaster
}

// Label names the region for assistive technology; it is
// "Notifications" unless set.
func (toaster *ToasterComponent) Label(text string) *ToasterComponent {
	toaster.element.Aria("label", text)
	return toaster
}

// Element returns the toaster's element.
func (toaster *ToasterComponent) Element() *element.HtmlElement { return toaster.element }
