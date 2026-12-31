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
	return CompanyLogoMarquee().Label("Companies that use gomix").Reverse()
}

func marqueeSpeed() IsComponent {
	return Stack(
		CompanyLogoMarquee().Label("Slow").Duration(40*time.Second).SpacingExtraLarge(),
		CompanyLogoMarquee().Label("Fast").Duration(8*time.Second).SpacingSmall(),
	).Gap(6)
}

func marqueeWithEdges() IsComponent {
	return CompanyLogoMarquee().Label("Companies that use gomix").Edges()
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
	return CompanyLogoMarquee().Label("Companies that use gomix").Paused()
}

// CompanyLogoMarquee is the marquee of logos the examples share.
func CompanyLogoMarquee() *MarqueeRootComponent {
	return Marquee(
		CompanyLogo(LuHexagon(), "Hexa"),
		CompanyLogo(LuTriangle(), "Delta"),
		CompanyLogo(LuCircle(), "Orbit"),
		CompanyLogo(LuSquare(), "Blocks"),
		CompanyLogo(LuStar(), "Stellar"),
		CompanyLogo(LuDiamond(), "Facet"),
	)
}

// CompanyLogo is one logo of the marquee: an icon and a name.
func CompanyLogo(logo IsComponent, name string) IsComponent {
	return HStack(
		Icon(logo).SizeLarge(),
		StyledText(Text(name)).AsSpan().SizeLg().WeightSemibold(),
	).Gap(2).Component().Opacity(Number(0.8))
}
