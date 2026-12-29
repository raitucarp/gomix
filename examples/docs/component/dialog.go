package component

func init() {
	Register(ComponentPage{
		Name:        "Dialog",
		Summary:     "A window over the page that asks for attention or input, and keeps the rest of the page out of reach until it closes.",
		AlsoKnownAs: []string{"Modal", "Alert dialog", "Dialog (Open UI)"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicDialog),
			Demonstrate("Sizes", dialogSizes),
			Demonstrate("Centred", centredDialog),
			Demonstrate("Scrolling inside or outside", dialogScrollBehaviors),
			Demonstrate("Alert dialog", alertDialog),
			Demonstrate("Dialog inside a dialog", nestedDialog),
		},
		Parts: []AnatomyPart{
			Anatomy("Dialog", "div", "Holds the trigger and the dialog, and the dialog's options."),
			Anatomy("DialogTrigger", "button", "Opens the dialog with the show-modal command."),
			Anatomy("DialogBackdrop", "(none)", "Dims the page behind the dialog through its ::backdrop."),
			Anatomy("DialogContent", "dialog", "The dialog element, holding the panel."),
			Anatomy("DialogHeader", "div", "Holds the title and description."),
			Anatomy("DialogTitle", "h2", "Names the dialog."),
			Anatomy("DialogDescription", "p", "Describes the dialog."),
			Anatomy("DialogBody", "div", "The dialog's main content, which scrolls."),
			Anatomy("DialogFooter", "div", "Holds the actions."),
			Anatomy("DialogActionTrigger", "button", "An action that closes the dialog, such as Cancel or Save."),
			Anatomy("DialogCloseTrigger", "button", "The close button in the corner."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Enter, Space", "On the trigger, opens the dialog and moves focus into it."),
			Keystroke("Tab, Shift Tab", "Moves focus between the dialog's controls; the page behind stays out of reach."),
			Keystroke("Escape", "Closes the dialog and returns focus to the trigger."),
		},
		Accessibility: []string{
			"The dialog is a native dialog element opened as a modal: the browser moves focus into it, makes the page behind it inert and returns focus to the trigger when it closes.",
			"The trigger opens it with the command and commandfor attributes, polyfilled where browsers lack them.",
			"The title labels the dialog and the description describes it, through aria-labelledby and aria-describedby.",
			"An alert dialog has the alertdialog role and closes only through its buttons or Escape, never by a click outside.",
		},
	})
}

func basicDialog() IsComponent {
	return Dialog("edit-profile",
		DialogTrigger(Text("Edit profile")),
		DialogBackdrop(),
		DialogContent(
			DialogHeader(
				DialogTitle(Text("Edit profile")),
				DialogDescription(Text("Change how others see you. Save when you are done.")),
			),
			DialogBody(Text("Your name and photo appear on your posts and comments.")),
			DialogFooter(
				DialogActionTrigger(Text("Cancel")),
				DialogActionTrigger(Text("Save")).VariantSolid(),
			),
			DialogCloseTrigger(),
		),
	)
}

func dialogSizes() IsComponent {
	return Div(
		sizedDialog("dialog-extra-small", "Extra small").SizeExtraSmall(),
		sizedDialog("dialog-small", "Small").SizeSmall(),
		sizedDialog("dialog-medium", "Medium").SizeMedium(),
		sizedDialog("dialog-large", "Large").SizeLarge(),
		sizedDialog("dialog-extra-large", "Extra large").SizeExtraLarge(),
		sizedDialog("dialog-cover", "Cover").SizeCover(),
		sizedDialog("dialog-full", "Full").SizeFull(),
	).Element().Style(CssFlex(), FlexWrap(), Gap(3))
}

func centredDialog() IsComponent {
	return Dialog("centred-dialog",
		DialogTrigger(Text("Open in the centre")),
		DialogBackdrop(),
		DialogContent(
			DialogHeader(DialogTitle(Text("Centred"))),
			DialogBody(Text("This dialog sits in the middle of the window.")),
			DialogFooter(DialogActionTrigger(Text("Close"))),
			DialogCloseTrigger(),
		),
	).PlacementCenter()
}

func dialogScrollBehaviors() IsComponent {
	return Div(
		longDialog("scroll-inside", "Scroll inside").ScrollBehaviorInside(),
		longDialog("scroll-outside", "Scroll outside").ScrollBehaviorOutside(),
	).Element().Style(CssFlex(), FlexWrap(), Gap(3))
}

func alertDialog() IsComponent {
	return Dialog("delete-project",
		DialogTrigger(Text("Delete project")),
		DialogBackdrop(),
		DialogContent(
			DialogHeader(
				DialogTitle(Text("Delete this project?")),
				DialogDescription(Text("Its files and history are removed for everyone. This cannot be undone.")),
			),
			DialogFooter(
				DialogActionTrigger(Text("Keep it")),
				DialogActionTrigger(Text("Delete")).VariantSolid(),
			),
		),
	).Alert().PaletteRed().PlacementCenter()
}

func nestedDialog() IsComponent {
	return Dialog("account-settings",
		DialogTrigger(Text("Account settings")),
		DialogBackdrop(),
		DialogContent(
			DialogHeader(DialogTitle(Text("Account settings"))),
			DialogBody(
				P(Text("Closing your account removes everything in it.")),
				Dialog("close-account",
					DialogTrigger(Text("Close account")),
					DialogBackdrop(),
					DialogContent(
						DialogHeader(DialogTitle(Text("Are you sure?"))),
						DialogFooter(
							DialogActionTrigger(Text("No")),
							DialogActionTrigger(Text("Yes, close it")).VariantSolid(),
						),
					),
				).SizeExtraSmall().PlacementCenter(),
			),
			DialogCloseTrigger(),
		),
	)
}

// sizedDialog is the dialog the size example opens in each size.
func sizedDialog(identifier string, label string) *DialogRootComponent {
	return Dialog(identifier,
		DialogTrigger(Text(label)),
		DialogBackdrop(),
		DialogContent(
			DialogHeader(DialogTitle(Text(label))),
			DialogBody(Text("The dialog grows with its size; cover and full fill the window.")),
			DialogFooter(DialogActionTrigger(Text("Close"))),
			DialogCloseTrigger(),
		),
	)
}

// longDialog is a dialog taller than the window.
func longDialog(identifier string, label string) *DialogRootComponent {
	paragraphs := []IsComponent{}
	for range 20 {
		paragraphs = append(paragraphs, P(Text("Terms apply to every order. Read them before you agree; they explain returns, refunds and delivery.")))
	}
	return Dialog(identifier,
		DialogTrigger(Text(label)),
		DialogBackdrop(),
		DialogContent(
			DialogHeader(DialogTitle(Text("Terms of service"))),
			DialogBody(paragraphs...).Element().Style(CssGrid(), Gap(3)),
			DialogFooter(DialogActionTrigger(Text("Agree")).VariantSolid()),
			DialogCloseTrigger(),
		),
	)
}
