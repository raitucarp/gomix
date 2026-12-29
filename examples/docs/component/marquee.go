package component

import "time"

func init() {
	Register(ComponentPage{
		Name:        "Marquee",
		Summary:     "Content that scrolls past in a seamless loop, such as a row of logos or a ticker.",
		AlsoKnownAs: []string{"Ticker", "Scroller", "Logo wall"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicMarquee),
			Demonstrate("Reverse", reverseMarquee),
			Demonstrate("Speed and spacing", marqueeSpeed),
			Demonstrate("Faded edges", marqueeWithEdges),
			Demonstrate("Vertical", verticalMarquee),
			Demonstrate("Paused", pausedMarquee),
		},
		Parts: []AnatomyPart{
			Anatomy("Marquee", "div", "A region announced as a marquee."),
			Anatomy("viewport", "div", "Clips the moving content."),
			Anatomy("content", "div", "The track, holding the items twice, that moves."),
			Anatomy("group", "div", "One copy of the items; the second is hidden from assistive technology."),
			Anatomy("MarqueeItem", "div", "One item."),
		},
		Accessibility: []string{
			"The marquee is a region with aria-roledescription \"marquee\"; name it with Label.",
			"The items are read once: their copy is aria-hidden and inert.",
			"It pauses while the pointer is over it or focus is inside it.",
			"It does not move at all for readers who prefer reduced motion: the copy is hidden and the items can be scrolled instead.",
		},
	})
}

func basicMarquee() IsComponent {
	return Marquee(
		Text("Fast to build"),
		Text("Typed styles"),
		Text("Server rendered"),
		Text("No build step"),
	).Label("Why gomix").SpacingExtraLarge()
}

func reverseMarquee() IsComponent {
	return companies().Label("Companies that use gomix").Reverse()
}

func marqueeSpeed() IsComponent {
	return Div(
		companies().Label("Slow").Duration(40*time.Second).SpacingExtraLarge(),
		companies().Label("Fast").Duration(8*time.Second).SpacingSmall(),
	).Element().Style(CssGrid(), Gap(6))
}

func marqueeWithEdges() IsComponent {
	return companies().Label("Companies that use gomix").Edges()
}

func verticalMarquee() IsComponent {
	return Marquee(
		Text("Order #1042 shipped"),
		Text("Ada joined the team"),
		Text("Version 2.0 released"),
		Text("Order #1043 delivered"),
		Text("New theme: Open Props"),
	).Label("Recent activity").OrientationVertical().SpacingSmall().Edges()
}

func pausedMarquee() IsComponent {
	return companies().Label("Companies that use gomix").Paused()
}

// companies is the marquee of logos the examples share.
func companies() *MarqueeRootComponent {
	return Marquee(
		company(LuHexagon(), "Hexa"),
		company(LuTriangle(), "Delta"),
		company(LuCircle(), "Orbit"),
		company(LuSquare(), "Blocks"),
		company(LuStar(), "Stellar"),
		company(LuDiamond(), "Facet"),
	)
}

// company is one logo of the marquee: an icon and a name.
func company(logo IsComponent, name string) *MarqueeItemComponent {
	item := MarqueeItem(Icon(logo).SizeLarge(), Span(Text(name)).Element().Style(TextLg(), FontSemibold()))
	item.Element().Style(Gap(2), Opacity(Number(0.8)))
	return item
}
