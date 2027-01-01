package popover

import (
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/element"
)

// anchor places positioner next to trigger at placement, replacing the
// placement it had. The positioner carries no styles of its own (the
// panel does), so its anchor styles can be rewritten.
func anchor(trigger *element.HtmlElement, positioner *element.HtmlElement, identifier string, placement behavior.Placement) {
	positioner.RemoveAttribute("data-style-default")
	positioner.RemoveAttribute("data-classname")
	behavior.Anchor(trigger, positioner, element.ElementIdentifier(identifier+"-trigger"), placement)
}
