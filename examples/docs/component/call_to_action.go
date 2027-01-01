package component

// callToActionStartedTrial is the event the call to action's button
// sends, with the analytics addon.
const callToActionStartedTrial AnalyticsEventName = "started_trial"

func init() {
	Register(ComponentPage{
		Name:        "CallToAction",
		Summary:     "A band that asks the visitor to act, usually at the end of a landing page.",
		AlsoKnownAs: []string{"CTA", "Banner", "Sign-up band"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicCallToAction),
			Demonstrate("Variants", callToActionVariants),
			Demonstrate("Split", splitCallToAction),
			Demonstrate("Counted with the analytics addon", countedCallToAction),
		},
		Parts: []AnatomyPart{
			Anatomy("CallToAction", "section", "The band, in the palette's colours."),
			Anatomy("CallToActionTitle", "h2", "What the visitor gains by acting."),
			Anatomy("CallToActionDescription", "p", "A line under the title, such as what it costs."),
			Anatomy("CallToActionActions", "div", "The buttons or links, after the text."),
		},
		Accessibility: []string{
			"The title is a second-level heading, so the band is found by heading navigation.",
			"The solid variant sets text in the palette's colour for text on a fill, which keeps its contrast.",
			"The actions always follow the text in the page, whichever side they show on.",
		},
	})
}

func basicCallToAction() IsComponent {
	return CallToAction(
		CallToActionTitle(Text("Ready for a calmer week?")),
		CallToActionDescription(Text("Start free; no card needed.")),
		CallToActionActions(Button(Text("Start for free"))),
	)
}

func callToActionVariants() IsComponent {
	return Stack(
		HarbourCallToAction().VariantSolid().PaletteTeal(),
		HarbourCallToAction().VariantSubtle().PaletteTeal(),
		HarbourCallToAction().VariantOutline().PaletteTeal(),
	).Gap(4)
}

// HarbourCallToAction is the call to action the variants example shows in
// each look.
func HarbourCallToAction() *CallToActionRootComponent {
	return CallToAction(
		CallToActionTitle(Text("Sail this weekend")),
		CallToActionActions(Button(Text("Book a crossing")).VariantOutline()),
	)
}

func splitCallToAction() IsComponent {
	return CallToAction(
		CallToActionTitle(Text("Bring your team along")),
		CallToActionDescription(Text("Shared projects are free for the first month.")),
		CallToActionActions(
			Button(Text("Invite your team")),
			Button(Text("Talk to us")).VariantOutline(),
		),
	).LayoutSplit().PaletteBlue()
}

// countedCallToAction marks its button with an event, which the analytics
// addon sends to every provider the page loads.
func countedCallToAction() IsComponent {
	return CallToAction(
		CallToActionTitle(Text("Try every feature for a month")),
		CallToActionActions(Analytics(Button(Text("Start your trial"))).Event(callToActionStartedTrial)),
	).VariantSolid().PaletteTeal()
}
