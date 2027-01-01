package popover

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a popover: its trigger and its floating content.
type RootComponent struct {
	element    *element.HtmlElement
	identifier string
	trigger    *TriggerComponent
	content    *ContentComponent
}

// Root renders a popover. identifier is the id of its popover element,
// and must be unique on the page. parts are the trigger and the content,
// which the popover places below the trigger.
func Root(identifier string, parts ...components.IsComponent) *RootComponent {
	popover := &RootComponent{element: element.Div().Element(), identifier: identifier}
	recipe.Part(popover.element, ui.RootPart)
	for _, part := range parts {
		switch part := part.(type) {
		case *TriggerComponent:
			popover.trigger = part
		case *ContentComponent:
			popover.content = part
		}
		popover.element.Children(part.Element())
	}
	popover.wire()
	return popover.Placement(ui.PlacementBottom)
}

// wire connects the parts: the trigger toggles the popover element, close
// triggers hide it, and the title and description label it.
func (popover *RootComponent) wire() {
	titled, described := false, false
	behavior.EachPart(popover.element, recipe.Name(), func(part behavior.WiredPart) {
		switch part.Name {
		case partTrigger:
			part.SetAttribute("popovertarget", popover.identifier)
			part.SetAttribute("aria-haspopup", "dialog")
			part.SetAttribute("aria-controls", popover.identifier)
		case partCloseTrigger:
			part.SetAttribute("popovertarget", popover.identifier)
			part.SetAttribute("popovertargetaction", "hide")
		case partTitle:
			if part.Index == 0 {
				part.SetAttribute("id", popover.identifier+"-title")
				titled = true
			}
		case partDescription:
			if part.Index == 0 {
				part.SetAttribute("id", popover.identifier+"-description")
				described = true
			}
		}
	})
	if popover.content == nil {
		return
	}
	content := popover.content.element
	content.Id(element.ElementIdentifier(popover.identifier))
	if titled {
		content.AriaLabelledBy(element.ElementIdentifier(popover.identifier + "-title"))
	}
	if described {
		content.AriaDescribedBy(element.ElementIdentifier(popover.identifier + "-description"))
	}
}

// Placement sets where the popover sits next to its trigger. It moves to
// the opposite side when there is no room.
func (popover *RootComponent) Placement(placement behavior.Placement) *RootComponent {
	if popover.trigger != nil && popover.content != nil {
		anchor(popover.trigger.element, popover.content.element, popover.identifier, placement)
	}
	return popover
}

// Size sets how wide the popover is.
func (popover *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(popover.element, ui.KeySize, string(size))
	return popover
}

// Palette sets the colours of the focus rings inside the popover.
func (popover *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(popover.element, palette)
	return popover
}

// Manual makes the popover stay open until its trigger or a close trigger
// closes it: Escape and clicks outside no longer dismiss it.
func (popover *RootComponent) Manual() *RootComponent {
	if popover.content != nil {
		popover.content.element.AddAttribute("popover", "manual")
	}
	return popover
}

// Element returns the popover's element.
func (popover *RootComponent) Element() *element.HtmlElement { return popover.element }

// Component returns the popover for utility styles.
func (popover *RootComponent) Component() *components.Comp {
	return &components.Comp{El: popover.element}
}
