package component

func init() {
	Register(ComponentPage{
		Name:        "Steps",
		Summary:     "The stages of a multi-step process, and how far the reader has come.",
		AlsoKnownAs: []string{"Stepper", "Wizard", "Progress steps"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicSteps),
			Demonstrate("Moving through the steps", interactiveSteps),
			Demonstrate("Variants", stepsVariants),
			Demonstrate("Sizes", stepsSizes),
			Demonstrate("Vertical", verticalSteps),
			Demonstrate("Clickable steps", clickableSteps),
			Demonstrate("Palettes", stepsPalettes),
		},
		Parts: []AnatomyPart{
			Anatomy("Steps", "div", "Holds the list, the panels and the triggers, and the current step."),
			Anatomy("StepsList", "ol", "The steps in order, numbered and joined by separators."),
			Anatomy("StepsItem", "li", "One step: its number or check mark, title and description."),
			Anatomy("StepsTitle", "span", "A step's name."),
			Anatomy("StepsDescription", "span", "A short note under the title."),
			Anatomy("StepsContent", "div", "The panel shown while its step is current."),
			Anatomy("StepsCompletedContent", "div", "The panel shown once every step is complete."),
			Anatomy("StepsPrevTrigger, StepsNextTrigger", "button", "Move to the previous or next step."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Moves focus through the triggers, and through the steps when they are clickable."),
			Keystroke("Enter, Space", "Activates the focused trigger or step."),
		},
		Accessibility: []string{
			"The steps are an ordered list, so readers hear how many there are and where each one falls.",
			"The current step is marked with aria-current=step; complete steps show a check mark and are named complete for assistive technology.",
			"The state of every step is rendered on the server, so a process kept on the server needs no JavaScript.",
		},
	})
}

func basicSteps() IsComponent {
	return Steps(
		StepsList(
			StepsItem(StepsTitle(Text("Contact")), StepsDescription(Text("Email and phone"))),
			StepsItem(StepsTitle(Text("Shipping")), StepsDescription(Text("Address"))),
			StepsItem(StepsTitle(Text("Payment")), StepsDescription(Text("Card details"))),
		),
	).DefaultStep(1)
}

func interactiveSteps() IsComponent {
	return Steps(
		StepsList(
			StepsItem(StepsTitle(Text("Account")), StepsDescription(Text("Name and email"))),
			StepsItem(StepsTitle(Text("Workspace")), StepsDescription(Text("Name your team"))),
			StepsItem(StepsTitle(Text("Invite")), StepsDescription(Text("Add colleagues"))),
		),
		StepsContent(0, StyledText(Text("Tell us who you are."))),
		StepsContent(1, StyledText(Text("Choose a name your colleagues will recognise."))),
		StepsContent(2, StyledText(Text("Invite up to five people; you can add more later."))),
		StepsCompletedContent(StyledText(Text("All done. Your workspace is ready."))),
		HStack(
			StepsPrevTrigger(Text("Back")),
			StepsNextTrigger(Text("Next")),
		).Gap(2),
	)
}

func stepsVariants() IsComponent {
	return Stack(
		CheckoutSteps().DefaultStep(1).VariantSolid(),
		CheckoutSteps().DefaultStep(1).VariantSubtle(),
	).Gap(8)
}

func stepsSizes() IsComponent {
	return Stack(
		CheckoutSteps().DefaultStep(1).SizeSmall(),
		CheckoutSteps().DefaultStep(1).SizeMedium(),
		CheckoutSteps().DefaultStep(1).SizeLarge(),
	).Gap(8)
}

func verticalSteps() IsComponent {
	return Steps(
		StepsList(
			StepsItem(StepsTitle(Text("Order placed")), StepsDescription(Text("Monday, 9:41"))),
			StepsItem(StepsTitle(Text("Packed")), StepsDescription(Text("Tuesday, 14:02"))),
			StepsItem(StepsTitle(Text("Out for delivery")), StepsDescription(Text("Expected today"))),
			StepsItem(StepsTitle(Text("Delivered"))),
		),
	).Vertical().DefaultStep(2)
}

func clickableSteps() IsComponent {
	return Steps(
		StepsList(
			StepsItem(StepsTitle(Text("Details"))),
			StepsItem(StepsTitle(Text("Design"))),
			StepsItem(StepsTitle(Text("Review"))),
		),
		StepsContent(0, StyledText(Text("Click any step to go straight to it."))),
		StepsContent(1, StyledText(Text("Pick a layout and colours."))),
		StepsContent(2, StyledText(Text("Check everything before you publish."))),
	).Clickable()
}

func stepsPalettes() IsComponent {
	return Stack(
		CheckoutSteps().DefaultStep(2).PaletteBlue(),
		CheckoutSteps().DefaultStep(2).PaletteGreen(),
		CheckoutSteps().DefaultStep(2).VariantSubtle().PalettePurple(),
	).Gap(8)
}

// CheckoutSteps is the steps the examples above restyle: contact,
// shipping and payment.
func CheckoutSteps() *StepsRootComponent {
	return Steps(
		StepsList(
			StepsItem(StepsTitle(Text("Contact")), StepsDescription(Text("Email and phone"))),
			StepsItem(StepsTitle(Text("Shipping")), StepsDescription(Text("Address"))),
			StepsItem(StepsTitle(Text("Payment")), StepsDescription(Text("Card details"))),
		),
	)
}
