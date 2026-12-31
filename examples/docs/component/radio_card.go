package component

func init() {
	Register(ComponentPage{
		Name:        "RadioCard",
		Summary:     "A set of options drawn as cards, of which the user picks exactly one.",
		AlsoKnownAs: []string{"Selectable card group", "Radio tile", "Card radio"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicRadioCards),
			Demonstrate("Variants", radioCardVariants),
			Demonstrate("Sizes", radioCardSizes),
			Demonstrate("With footer", radioCardsWithAddons),
			Demonstrate("Without indicator", radioCardsWithoutIndicator),
			Demonstrate("States", radioCardStates),
			Demonstrate("Vertical", verticalRadioCards),
		},
		Parts: []AnatomyPart{
			Anatomy("RadioCardGroup", "div", "Lays out the cards and names them together; role radiogroup."),
			Anatomy("RadioCard", "label", "One card, around a native radio input."),
			Anatomy("RadioCardLabel", "span", "The title of the card."),
			Anatomy("RadioCardDescription", "span", "Detail under the title."),
			Anatomy("indicator", "span", "The circle in the corner of the card."),
			Anatomy("RadioCardAddon", "div", "A footer across the bottom of the card."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Moves focus into the group, to the selected card, and out of it."),
			Keystroke("Arrow keys", "Select the next or previous card."),
			Keystroke("Space", "Selects the focused card."),
		},
		Accessibility: []string{
			"Each card is the label of a native radio input and the cards share one name: the browser keeps one selected, moves with the arrow keys and submits the value, without script.",
			"The focus ring is drawn around the whole card.",
			"Name the group with the legend of a Fieldset or the label of a Field around it.",
		},
	})
}

// PricingPlanCards is the plan choice the examples below restyle; name keeps
// each group apart, so groups on one page do not share a selection.
func PricingPlanCards(name string) *RadioCardGroupComponent {
	return RadioCardGroup(
		RadioCard(RadioCardLabel(Text("Hobby")), RadioCardDescription(Text("One project, community help."))).Value("hobby"),
		RadioCard(RadioCardLabel(Text("Pro")), RadioCardDescription(Text("Unlimited projects, email help."))).Value("pro"),
		RadioCard(RadioCardLabel(Text("Team")), RadioCardDescription(Text("Shared projects and roles."))).Value("team"),
	).Name(name).DefaultValue("pro")
}

func basicRadioCards() IsComponent {
	return RadioCardGroup(
		RadioCard(RadioCardLabel(Text("Hobby")), RadioCardDescription(Text("One project, community help."))).Value("hobby"),
		RadioCard(RadioCardLabel(Text("Pro")), RadioCardDescription(Text("Unlimited projects, email help."))).Value("pro"),
		RadioCard(RadioCardLabel(Text("Team")), RadioCardDescription(Text("Shared projects and roles."))).Value("team"),
	).Name("plan").DefaultValue("pro")
}

func radioCardVariants() IsComponent {
	return Stack(
		PricingPlanCards("plan-outline").VariantOutline(),
		PricingPlanCards("plan-surface").VariantSurface(),
		PricingPlanCards("plan-subtle").VariantSubtle(),
		PricingPlanCards("plan-solid").VariantSolid(),
	).Gap(6)
}

func radioCardSizes() IsComponent {
	return Stack(
		PricingPlanCards("plan-small").SizeSmall(),
		PricingPlanCards("plan-medium").SizeMedium(),
		PricingPlanCards("plan-large").SizeLarge(),
	).Gap(6)
}

func radioCardsWithAddons() IsComponent {
	return RadioCardGroup(
		RadioCard(
			RadioCardLabel(Text("Monthly")),
			RadioCardDescription(Text("Cancel at any time.")),
			RadioCardAddon(Text("$12 a month")),
		).Value("monthly"),
		RadioCard(
			RadioCardLabel(Text("Yearly")),
			RadioCardDescription(Text("Two months free.")),
			RadioCardAddon(Text("$120 a year")),
		).Value("yearly"),
	).Name("billing").DefaultValue("yearly").PaletteGreen()
}

func radioCardsWithoutIndicator() IsComponent {
	return RadioCardGroup(
		RadioCard(RadioCardLabel(Text("S"))).Value("s"),
		RadioCard(RadioCardLabel(Text("M"))).Value("m"),
		RadioCard(RadioCardLabel(Text("L"))).Value("l"),
		RadioCard(RadioCardLabel(Text("XL"))).Value("xl").Disabled(),
	).Name("size").DefaultValue("m").HideIndicator().VariantSurface()
}

func radioCardStates() IsComponent {
	return Stack(
		PricingPlanCards("plan-invalid").Invalid(),
		PricingPlanCards("plan-read-only").ReadOnly(),
		PricingPlanCards("plan-disabled").Disabled(),
	).Gap(6)
}

func verticalRadioCards() IsComponent {
	return Field(
		FieldLabel(Text("Plan")),
		PricingPlanCards("plan-vertical").OrientationVertical().PaletteBlue(),
		FieldHelperText(Text("You can change plans at any time.")),
	)
}
