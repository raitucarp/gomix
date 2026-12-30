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
		TimelineItem(TimelineIndicator(Icon(LuCreditCard())), event("Paid", "Monday, 09:12")),
		TimelineItem(TimelineIndicator(Icon(LuPackage())), event("Packed", "Monday, 14:30")),
		TimelineItem(TimelineIndicator(Icon(LuTruck())), event("Shipped", "Tuesday, 08:05")),
		TimelineItem(TimelineIndicator(Icon(LuHouse())), event("Delivered", "Wednesday, 11:47")),
	).SizeLarge().PaletteGreen()
}

func timelineVariants() IsComponent {
	return Div(
		shipping().VariantSolid(),
		shipping().VariantSubtle(),
		shipping().VariantOutline(),
		shipping().VariantPlain(),
	).Element().Style(CssGrid(), GridCols(4), Gap(6))
}

func timelineSizes() IsComponent {
	return Div(
		shipping().SizeSmall(),
		shipping().SizeMedium(),
		shipping().SizeLarge(),
		shipping().SizeExtraLarge(),
	).Element().Style(CssGrid(), GridCols(4), Gap(6))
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
		TimelineItem(TimelineIndicator(Text("1")), event("Idea", "January")),
		TimelineItem(TimelineIndicator(Text("2")), event("Prototype", "March")),
		TimelineItem(TimelineIndicator(Text("3")), event("Beta", "June")),
		TimelineItem(TimelineIndicator(Text("4")), event("Launch", "September")),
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

// shipping is the timeline the examples share.
func shipping() *TimelineRootComponent {
	return Timeline(
		TimelineItem(TimelineIndicator(), event("Ordered", "Monday")),
		TimelineItem(TimelineIndicator(), event("Shipped", "Tuesday")),
		TimelineItem(TimelineIndicator(), event("Delivered", "Wednesday")),
	)
}

// event is the content of a timeline item: a title and when it happened.
func event(title, when string) *TimelineContentComponent {
	return TimelineContent(TimelineTitle(Text(title)), TimelineDescription(Text(when)))
}
