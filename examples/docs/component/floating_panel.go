package component

func init() {
	Register(ComponentPage{
		Name:        "FloatingPanel",
		Summary:     "A panel that floats over the page and can be moved, resized, minimized and maximized, such as a chat window or an inspector.",
		AlsoKnownAs: []string{"Floating window", "Draggable panel"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicFloatingPanel),
			Demonstrate("Size and position", placedFloatingPanel),
			Demonstrate("Fixed in place", fixedFloatingPanel),
		},
		Parts: []AnatomyPart{
			Anatomy("FloatingPanel", "div", "Holds the trigger and the panel, and the panel's options."),
			Anatomy("FloatingPanelTrigger", "button", "Opens and closes the panel."),
			Anatomy("FloatingPanelContent", "div[popover=manual][role=dialog]", "The panel, placed and sized by its behaviour."),
			Anatomy("FloatingPanelHeader", "div", "The title bar: dragging it or using the arrow keys on it moves the panel."),
			Anatomy("FloatingPanelTitle", "h2", "Names the panel."),
			Anatomy("FloatingPanelControl", "div", "Holds the stage and close triggers."),
			Anatomy("FloatingPanelStageTrigger", "button", "Minimizes, maximizes or restores the panel."),
			Anatomy("FloatingPanelCloseTrigger", "button", "Closes the panel."),
			Anatomy("FloatingPanelBody", "div", "The panel's main content, which scrolls."),
			Anatomy("(resize triggers)", "div", "One on each edge and corner; dragging resizes the panel."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Enter, Space", "On the trigger, opens or closes the panel."),
			Keystroke("Arrow keys", "On the header, moves the panel 10 pixels."),
			Keystroke("Shift Arrow keys", "On the header, moves the panel 50 pixels."),
			Keystroke("Escape", "Inside the panel, closes it."),
		},
		Accessibility: []string{
			"The panel is a non-modal dialog labelled by its title: the page behind stays usable.",
			"Its header takes focus so keyboard users can move the panel, not only pointer users.",
			"The stage trigger of the current stage hides, and focus moves to the next stage trigger.",
		},
	})
}

func basicFloatingPanel() IsComponent {
	return FloatingPanel("notes-panel",
		FloatingPanelTrigger(Text("Open notes")),
		FloatingPanelContent(
			FloatingPanelHeader(
				FloatingPanelTitle(Text("Notes")),
				FloatingPanelStageControls(),
			),
			FloatingPanelBody(Text("Drag the header to move this panel, and its edges to resize it.")),
		),
	)
}

func placedFloatingPanel() IsComponent {
	return FloatingPanel("inspector-panel",
		FloatingPanelTrigger(Text("Open inspector")),
		FloatingPanelContent(
			FloatingPanelHeader(
				FloatingPanelTitle(Text("Inspector")),
				FloatingPanelStageControls(),
			),
			FloatingPanelBody(Text("This panel opens 24 pixels from the top-left corner at 400 by 300 pixels.")),
		),
	).DefaultSize(400, 300).DefaultPosition(24, 24).MinimumSize(280, 160).SizeSmall()
}

func fixedFloatingPanel() IsComponent {
	return FloatingPanel("fixed-panel",
		FloatingPanelTrigger(Text("Open fixed panel")),
		FloatingPanelContent(
			FloatingPanelHeader(
				FloatingPanelTitle(Text("Fixed")),
				FloatingPanelControl(FloatingPanelCloseTrigger()),
			),
			FloatingPanelBody(Text("This panel can neither be moved nor resized.")),
		),
	).DisableDrag().DisableResize()
}

// FloatingPanelStageControls are the stage and close triggers of the
// examples above.
func FloatingPanelStageControls() IsComponent {
	return FloatingPanelControl(
		FloatingPanelStageTrigger(FloatingPanelStageMinimized),
		FloatingPanelStageTrigger(FloatingPanelStageMaximized),
		FloatingPanelStageTrigger(FloatingPanelStageDefault),
		FloatingPanelCloseTrigger(),
	)
}
