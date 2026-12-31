package component

func init() {
	Register(ComponentPage{
		Name:        "Timeline",
		Summary:     "Events in the order they happened, joined by a line.",
		AlsoKnownAs: []string{"Activity feed", "History", "Steps"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicTimeline),
			Demonstrate("Icons", timelineWithIcons),
			Demonstrate("Variants", timelineVariants),
			Demonstrate("Sizes", timelineSizes),
			Demonstrate("Content before the line", timelineWithTimes),
			Demonstrate("Alternating", alternatingTimeline),
			Demonstrate("Rich content", timelineWithCards),
		},
		Parts: []AnatomyPart{
			Anatomy("Timeline", "ol", "The events, in order."),
			Anatomy("TimelineItem", "li", "One event."),
			Anatomy("connector", "div", "The line and the indicator, hidden from assistive technology."),
			Anatomy("TimelineIndicator", "div", "The mark on the line: a dot, an icon or a number."),
			Anatomy("TimelineContent", "div", "What the item says about its event."),
			Anatomy("TimelineTitle", "div", "The name of the event."),
			Anatomy("TimelineDescription", "div", "The detail under the title, such as when it happened."),
		},
		Accessibility: []string{
			"A timeline is an ordered list, so screen readers announce how many events there are and which one is being read.",
			"The line and indicators are decorative and hidden: put everything an indicator means, such as a status, in the item's text.",
		},
	})
}

func basicTimeline() IsComponent {
	return Timeline(
		TimelineItem(TimelineIndicator(), TimelineContent(TimelineTitle(Text("Ordered")), TimelineDescription(Text("Monday")))),
		TimelineItem(TimelineIndicator(), TimelineContent(TimelineTitle(Text("Shipped")), TimelineDescription(Text("Tuesday")))),
		TimelineItem(TimelineIndicator(), TimelineContent(TimelineTitle(Text("Delivered")), TimelineDescription(Text("Wednesday")))),
	)
}

func timelineWithIcons() IsComponent {
	return Timeline(
		TimelineItem(TimelineIndicator(Icon(LuCreditCard())), TimelineEvent("Paid", "Monday, 09:12")),
		TimelineItem(TimelineIndicator(Icon(LuPackage())), TimelineEvent("Packed", "Monday, 14:30")),
		TimelineItem(TimelineIndicator(Icon(LuTruck())), TimelineEvent("Shipped", "Tuesday, 08:05")),
		TimelineItem(TimelineIndicator(Icon(LuHouse())), TimelineEvent("Delivered", "Wednesday, 11:47")),
	).SizeLarge().PaletteGreen()
}

func timelineVariants() IsComponent {
	return SimpleGrid(
		ShippingTimeline().VariantSolid(),
		ShippingTimeline().VariantSubtle(),
		ShippingTimeline().VariantOutline(),
		ShippingTimeline().VariantPlain(),
	).Columns(4).Gap(6)
}

func timelineSizes() IsComponent {
	return SimpleGrid(
		ShippingTimeline().SizeSmall(),
		ShippingTimeline().SizeMedium(),
		ShippingTimeline().SizeLarge(),
		ShippingTimeline().SizeExtraLarge(),
	).Columns(4).Gap(6)
}

func timelineWithTimes() IsComponent {
	return Timeline(
		TimelineItem(TimelineIndicator(), TimelineContent(TimelineTitle(Text("Stand-up")))).
			Before(TimelineContent(TimelineDescription(Text("09:00")))),
		TimelineItem(TimelineIndicator(), TimelineContent(TimelineTitle(Text("Design review")))).
			Before(TimelineContent(TimelineDescription(Text("11:30")))),
		TimelineItem(TimelineIndicator(), TimelineContent(TimelineTitle(Text("Release")))).
			Before(TimelineContent(TimelineDescription(Text("16:00")))),
	).VariantOutline().PaletteBlue()
}

func alternatingTimeline() IsComponent {
	return Timeline(
		TimelineItem(TimelineIndicator(Text("1")), TimelineEvent("Idea", "January")),
		TimelineItem(TimelineIndicator(Text("2")), TimelineEvent("Prototype", "March")),
		TimelineItem(TimelineIndicator(Text("3")), TimelineEvent("Beta", "June")),
		TimelineItem(TimelineIndicator(Text("4")), TimelineEvent("Launch", "September")),
	).Alternating().SizeLarge().PalettePurple()
}

func timelineWithCards() IsComponent {
	return Timeline(
		TimelineItem(
			TimelineIndicator(Avatar("Ada Lovelace").SizeExtraSmall()),
			TimelineContent(
				TimelineTitle(Text("Ada Lovelace commented")),
				Card(CardBody(Text("Looks good to me. Ship it!"))).SizeSmall(),
			),
		),
		TimelineItem(
			TimelineIndicator(Icon(LuGitCommitHorizontal())),
			TimelineContent(
				TimelineTitle(Text("Grace Hopper pushed 3 commits")),
				TimelineDescription(Text("2 hours ago")),
			),
		),
	).VariantPlain().SizeLarge()
}

// ShippingTimeline is the timeline the examples share.
func ShippingTimeline() *TimelineRootComponent {
	return Timeline(
		TimelineItem(TimelineIndicator(), TimelineEvent("Ordered", "Monday")),
		TimelineItem(TimelineIndicator(), TimelineEvent("Shipped", "Tuesday")),
		TimelineItem(TimelineIndicator(), TimelineEvent("Delivered", "Wednesday")),
	)
}

// TimelineEvent is the content of a timeline item: a title and when it happened.
func TimelineEvent(title, when string) *TimelineContentComponent {
	return TimelineContent(TimelineTitle(Text(title)), TimelineDescription(Text(when)))
}
