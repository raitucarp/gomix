package component

func init() {
	Register(ComponentPage{
		Name:        "Pricing",
		Summary:     "The plans a product sells, side by side, with one highlighted and a switch between monthly and yearly prices.",
		AlsoKnownAs: []string{"Pricing table", "Plans", "Price cards"},
		Examples: []Demonstration{
			Demonstrate("Plans with a period switch", pricingWithSwitch),
			Demonstrate("One price per plan", pricingWithoutSwitch),
		},
		Parts: []AnatomyPart{
			Anatomy("Pricing", "div", "Holds the switch and the plans."),
			Anatomy("switch", "fieldset", "A radio group of periods, written by Switch; its legend names it for assistive technology."),
			Anatomy("PricingPeriodOption", "label", "One period: a radio button and its label."),
			Anatomy("PricingPlan", "div", "One plan; its name is a third-level heading."),
			Anatomy("badge", "span", "The label of the highlighted plan, such as \"Most popular\"."),
			Anatomy("price", "p", "An amount and its unit; a price for a period shows while that period is chosen."),
			Anatomy("features", "ul", "What the plan includes, each after a check mark."),
			Anatomy("action", "div", "The button or link that chooses the plan."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Moves focus into the period switch, then to each plan's action."),
			Keystroke("Arrow keys", "Choose another period, as in any radio group."),
		},
		Accessibility: []string{
			"The switch is a native radio group in a fieldset, labelled by its legend, so screen readers announce the choice and how many periods there are.",
			"Prices for the periods not chosen are hidden by the stylesheet, so they are neither seen nor read; it works without a script.",
			"Check marks are hidden from assistive technology: each feature is read as a list item.",
			"The highlighted plan's badge is text inside the plan, so it is read with the plan's name, not shown by colour alone.",
		},
	})
}

func pricingWithSwitch() IsComponent {
	return Pricing(
		PricingPlan(Text("Personal")).
			Description(Text("For one person and one device.")).
			Price(Text("Free"), Text("for ever")).
			Features(Text("Unlimited tasks"), Text("Notes and reminders"), Text("One device")).
			Action(Button(Text("Start for free")).VariantOutline()),
		PricingPlan(Text("Pro")).
			Description(Text("For people who work everywhere.")).
			PriceFor(PricingPeriodMonthly, Text("€6"), Text("a month")).
			PriceFor(PricingPeriodYearly, Text("€60"), Text("a year")).
			Features(Text("Everything in Personal"), Text("All your devices"), Text("Offline mode")).
			Action(Button(Text("Choose Pro"))).
			Highlighted(Text("Most popular")),
		PricingPlan(Text("Team")).
			Description(Text("For teams that plan together.")).
			PriceFor(PricingPeriodMonthly, Text("€12"), Text("a seat a month")).
			PriceFor(PricingPeriodYearly, Text("€120"), Text("a seat a year")).
			Features(Text("Everything in Pro"), Text("Shared projects"), Text("Priority support")).
			Action(Button(Text("Choose Team")).VariantOutline()),
	).Switch("billing", Text("Billing period"),
		PricingPeriodOption(PricingPeriodMonthly, Text("Monthly")),
		PricingPeriodOption(PricingPeriodYearly, Text("Yearly, two months free")),
	)
}

func pricingWithoutSwitch() IsComponent {
	return Pricing(
		PricingPlan(Text("Day pass")).
			Price(Text("€9"), Text("a day")).
			Features(Text("Any ferry, any island")).
			Action(Button(Text("Buy a day pass")).VariantOutline()),
		PricingPlan(Text("Season ticket")).
			Price(Text("€190"), Text("April to October")).
			Features(Text("Any ferry, any island"), Text("A seat on the upper deck")).
			Action(Button(Text("Buy a season ticket"))).
			Highlighted(Text("Best value")),
	)
}
