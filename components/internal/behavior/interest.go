package behavior

import (
	"time"

	"github.com/raitucarp/gomix/addons/alpinejs"
	"github.com/raitucarp/gomix/element"
)

// InterestOptions configure Interest.
type InterestOptions struct {
	// OpenDelay is how long the pointer rests on the trigger before the
	// popover shows; zero means 400ms.
	OpenDelay time.Duration
	// CloseDelay is how long the popover stays after the pointer leaves
	// the trigger and the popover; zero means 150ms.
	CloseDelay time.Duration
	// Native hands showing and hiding to the browser's interest invokers
	// (the interestfor attribute) where they are supported. The trigger
	// must then be a link or a button.
	Native bool
	// Disabled keeps the popover from showing.
	Disabled bool
}

// interestOptions is the options object gomixInterest takes.
type interestOptions struct {
	Target     string `json:"target"`
	OpenDelay  int64  `json:"openDelay,omitempty"`
	CloseDelay int64  `json:"closeDelay,omitempty"`
	Native     bool   `json:"native,omitempty"`
	Disabled   bool   `json:"disabled,omitempty"`
}

// Interest shows the popover whose id is target while the user shows
// interest in trigger, as Open UI's interest invokers do: hovering it,
// after a delay, or focusing it. The popover stays while the pointer is
// over it, and hides when interest ends or on Escape. trigger takes the
// behaviour's x-data.
func Interest(trigger *element.HtmlElement, target element.ElementIdentifier, options InterestOptions) {
	if options.Native && !options.Disabled {
		trigger.AddAttribute("interestfor", string(target))
	}
	alpinejs.Alpine(trigger).Data(interestData.with(interestOptions{
		Target:     string(target),
		OpenDelay:  options.OpenDelay.Milliseconds(),
		CloseDelay: options.CloseDelay.Milliseconds(),
		Native:     options.Native,
		Disabled:   options.Disabled,
	}))
}
