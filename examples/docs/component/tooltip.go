package component

import "time"

func init() {
	Register(ComponentPage{
		Name:        "Tooltip",
		Summary:     "A short label that appears while a control is hovered or focused, naming or explaining it.",
		AlsoKnownAs: []string{"Hint", "Tooltip (Open UI)"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicTooltip),
			Demonstrate("With an arrow", tooltipWithArrow),
			Demonstrate("Placements", tooltipPlacements),
			Demonstrate("Delays", tooltipDelays),
			Demonstrate("Disabled", disabledTooltip),
		},
		Parts: []AnatomyPart{
			Anatomy("Tooltip", "span", "Holds the trigger and the label, and the tooltip's options."),
			Anatomy("TooltipTrigger", "button", "The control the tooltip describes."),
			Anatomy("TooltipContent", "div[popover=hint]", "The label, anchored to the trigger."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Focusing the trigger shows the tooltip; moving focus away hides it."),
			Keystroke("Escape", "Hides the tooltip."),
		},
		Accessibility: []string{
			"The label is a hint popover with the tooltip role, and describes the trigger through aria-describedby.",
			"It shows after a short delay on hover and at once on focus, and stays while the pointer moves onto it.",
			"A hint popover does not close other popovers, so a tooltip inside a menu or popover leaves it open.",
			"Keep tooltips to a few words: they cannot hold links or buttons. Use a toggle tip or popover for more.",
		},
	})
}

func basicTooltip() IsComponent {
	return Tooltip("save-tooltip",
		TooltipTrigger(Text("Save")),
		TooltipContent(Text("Save your changes (Ctrl S)")),
	)
}

func tooltipWithArrow() IsComponent {
	return Tooltip("arrow-tooltip",
		TooltipTrigger(Text("Publish")),
		TooltipContent(Text("Make this page public")),
	).ShowArrow()
}

func tooltipPlacements() IsComponent {
	return Div(
		Tooltip("tooltip-top", TooltipTrigger(Text("Top")), TooltipContent(Text("Above"))).PlacementTop().ShowArrow(),
		Tooltip("tooltip-bottom", TooltipTrigger(Text("Bottom")), TooltipContent(Text("Below"))).PlacementBottom().ShowArrow(),
		Tooltip("tooltip-left", TooltipTrigger(Text("Left")), TooltipContent(Text("To the left"))).PlacementLeft().ShowArrow(),
		Tooltip("tooltip-right", TooltipTrigger(Text("Right")), TooltipContent(Text("To the right"))).PlacementRight().ShowArrow(),
	).Element().Style(CssFlex(), FlexWrap(), Gap(3), Py(8), JustifyCenter())
}

func tooltipDelays() IsComponent {
	return Div(
		Tooltip("instant-tooltip", TooltipTrigger(Text("At once")), TooltipContent(Text("No delay"))).OpenDelay(0),
		Tooltip("slow-tooltip", TooltipTrigger(Text("After a second")), TooltipContent(Text("One second delay"))).OpenDelay(time.Second),
	).Element().Style(CssFlex(), FlexWrap(), Gap(3))
}

func disabledTooltip() IsComponent {
	return Tooltip("disabled-tooltip",
		TooltipTrigger(Text("No tooltip")),
		TooltipContent(Text("Never shown")),
	).Disabled()
}
