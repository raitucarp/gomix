package main

type ComponentGroup struct {
	label string
	links []ComponentLink
}

type ComponentLink struct {
	label string
	url   string
}

var componentsGroup = []ComponentGroup{
	{
		label: "Typography",
		links: []ComponentLink{
			{label: "List", url: "/components/list"},
			{label: "Link", url: "/components/link"},
		},
	},
	{
		label: "Layout",
		links: []ComponentLink{
			{label: "Stack", url: "/components/stack"},
			{label: "Card", url: "/components/card"},
		},
	},
}

func SidebarLink(link ComponentLink) IsComponent {
	return ListItem(
		Link(HtmlText(link.label)).
			Href(link.url).
			Component().
			WFull().
			Block().
			StyleHover(BgSlateAlpha(200)).
			NoUnderline().
			P(2),
	)
}

func ComponentNav(item ComponentLink, index int) IsComponent {
	return SidebarLink(item)
}

func ToComponentGroup(group ComponentGroup, index int) IsComponent {
	return AccordionItem(
		Text(group.label).Component().FontBold().P(2),
		List().
			Ordered(
				ForEach(group.links...).
					Map(ComponentNav),
			).
			Unstyled(),
	)
}

func Sidebar() IsComponent {
	return Accordion(
		ForEach(componentsGroup...).
			Map(ToComponentGroup),
	).
		Component().
		// As(Aside()).
		StyleHover(
			OverflowYScroll(),
		).
		MinWBy(Rem(13)).
		OverflowHidden().
		HFull()
}
