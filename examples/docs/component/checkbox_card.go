package component

func init() {
	Register(ComponentPage{
		Name:        "CheckboxCard",
		Summary:     "An option drawn as a card, with a title, a description and a footer, that the user selects or deselects.",
		AlsoKnownAs: []string{"Selectable card", "Checkbox tile"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicCheckboxCard),
			Demonstrate("Variants", checkboxCardVariants),
			Demonstrate("Sizes", checkboxCardSizes),
			Demonstrate("With footer", checkboxCardsWithAddons),
			Demonstrate("Without indicator", checkboxCardsWithoutIndicator),
			Demonstrate("States", checkboxCardStates),
			Demonstrate("Vertical group", verticalCheckboxCards),
		},
		Parts: []AnatomyPart{
			Anatomy("CheckboxCard", "label", "The card, around a native checkbox input; clicking anywhere on it toggles the option."),
			Anatomy("CheckboxCardLabel", "span", "The title of the card."),
			Anatomy("CheckboxCardDescription", "span", "Detail under the title."),
			Anatomy("indicator", "span", "The check box in the corner of the card."),
			Anatomy("CheckboxCardAddon", "div", "A footer across the bottom of the card."),
			Anatomy("CheckboxCardGroup", "div", "Lays out cards and names them together; role group."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Space", "Toggles the focused card."),
			Keystroke("Tab", "Moves focus to the next card."),
		},
		Accessibility: []string{
			"Each card is the label of a native checkbox: it is announced with its title, description and state, and submits its value with the form without script.",
			"The focus ring is drawn around the whole card.",
			"Name a group with the legend of a Fieldset around it.",
		},
	})
}

// HostingAddonCards is a group of three hosting add-ons, with backups
// selected, for comparing looks.
func HostingAddonCards() *CheckboxCardGroupComponent {
	return CheckboxCardGroup(
		CheckboxCard(
			CheckboxCardLabel(Text("Analytics")),
			CheckboxCardDescription(Text("Page views, visitors and referrers.")),
		).Value("analytics"),
		CheckboxCard(
			CheckboxCardLabel(Text("Backups")),
			CheckboxCardDescription(Text("A copy of every site, every night.")),
		).Value("backups"),
		CheckboxCard(
			CheckboxCardLabel(Text("Custom domain")),
			CheckboxCardDescription(Text("Serve the site from your own address.")),
		).Value("domain"),
	).Name("addons").DefaultValue("backups")
}

func basicCheckboxCard() IsComponent {
	return CheckboxCard(
		CheckboxCardLabel(Text("Keep me signed in")),
		CheckboxCardDescription(Text("For 30 days on this device.")),
	).Name("remember")
}

func checkboxCardVariants() IsComponent {
	return Stack(
		HostingAddonCards().VariantOutline(),
		HostingAddonCards().VariantSurface(),
		HostingAddonCards().VariantSubtle(),
		HostingAddonCards().VariantSolid(),
	).Gap(6)
}

func checkboxCardSizes() IsComponent {
	return Stack(
		HostingAddonCards().SizeSmall(),
		HostingAddonCards().SizeMedium(),
		HostingAddonCards().SizeLarge(),
	).Gap(6)
}

func checkboxCardsWithAddons() IsComponent {
	return CheckboxCardGroup(
		CheckboxCard(
			CheckboxCardLabel(Text("Priority support")),
			CheckboxCardDescription(Text("An answer within an hour.")),
			CheckboxCardAddon(Text("$20 a month")),
		).Value("support"),
		CheckboxCard(
			CheckboxCardLabel(Text("Extra storage")),
			CheckboxCardDescription(Text("100 GB more for files and images.")),
			CheckboxCardAddon(Text("$5 a month")),
		).Value("storage"),
	).Name("extras").PalettePurple()
}

func checkboxCardsWithoutIndicator() IsComponent {
	return CheckboxCardGroup(
		CheckboxCard(CheckboxCardLabel(Text("Monday"))).Value("monday").HideIndicator(),
		CheckboxCard(CheckboxCardLabel(Text("Wednesday"))).Value("wednesday").HideIndicator(),
		CheckboxCard(CheckboxCardLabel(Text("Friday"))).Value("friday").HideIndicator(),
	).Name("days").DefaultValue("wednesday").VariantSurface()
}

func checkboxCardStates() IsComponent {
	return CheckboxCardGroup(
		CheckboxCard(CheckboxCardLabel(Text("Required")), CheckboxCardDescription(Text("Must be selected to submit."))).Required(),
		CheckboxCard(CheckboxCardLabel(Text("Invalid")), CheckboxCardDescription(Text("Drawn with a red border."))).Invalid(),
		CheckboxCard(CheckboxCardLabel(Text("Read-only")), CheckboxCardDescription(Text("Selected, and stays that way."))).Checked().ReadOnly(),
		CheckboxCard(CheckboxCardLabel(Text("Disabled")), CheckboxCardDescription(Text("Not available on this plan."))).Disabled(),
	)
}

func verticalCheckboxCards() IsComponent {
	return Fieldset(
		FieldsetLegend(Text("Add-ons")),
		FieldsetContent(HostingAddonCards().OrientationVertical().PaletteTeal()),
	)
}
