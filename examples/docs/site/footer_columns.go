package site

// footerColumn is a titled list of links in the footer.
type footerColumn struct {
	title string
	links []footerLink
}

// footerLink is a link in a footer column, led by its icon: a section's
// own icon for a section, so the footer, the bar at the top and the
// sidebar agree.
type footerLink struct {
	text    string
	address string
	icon    func() IsComponent
}

// sectionFooterLink is the footer link to section, under its own title.
func sectionFooterLink(section SiteSection) footerLink {
	return footerLink{section.Title, string(section.Path), func() IsComponent { return sectionIcon(section) }}
}

var footerColumns = []footerColumn{
	{"Learn", []footerLink{
		{"Introduction", string(GettingStarted.Path), func() IsComponent { return LuRocket() }},
		{"Quick start", string(GettingStarted.Path) + "quick-start", func() IsComponent { return LuZap() }},
		sectionFooterLink(Guides),
		sectionFooterLink(Tutorials),
	}},
	{"Build", []footerLink{
		sectionFooterLink(Components),
		sectionFooterLink(Templates),
		sectionFooterLink(Styles),
		sectionFooterLink(Icons),
		sectionFooterLink(Addons),
	}},
	{"Project", []footerLink{
		sectionFooterLink(Reference),
		{"Source", sourceAddress, func() IsComponent { return LuGithub() }},
		{"Report an issue", sourceAddress + "/issues", func() IsComponent { return LuBug() }},
		{"Credits", string(GettingStarted.Path) + "credits", func() IsComponent { return LuHeart() }},
	}},
}

// footerLinkColumns lays the footer's columns out side by side.
func footerLinkColumns() IsComponent {
	columns := Div().Element().Style(footerColumnsStyle...)
	for _, column := range footerColumns {
		list := Ul().Element().Style(footerListStyle...)
		for _, entry := range column.links {
			list.Children(Li(A(
				Span(Icon(entry.icon()).SizeInherit()).Element().Style(footerLinkIconStyle...),
				Text(entry.text),
			).Href(entry.address).Element().Style(footerLinkStyle...)))
		}
		columns.Children(Div(P(Text(column.title)).Element().Style(footerHeadingStyle...), list))
	}
	return columns
}

var (
	footerColumnsStyle  = []ApplyProp{CssGrid(), GridCols(2), Gap(8), Sm(GridCols(3))}
	footerHeadingStyle  = []ApplyProp{M(0), Mb(3), TextSm(), FontSemibold()}
	footerListStyle     = []ApplyProp{ListNone(), M(0), CssP(0), CssFlex(), FlexCol(), Gap(2.5)}
	footerLinkStyle     = []ApplyProp{CssFlex(), ItemsCenter(), Gap(2), TextSm(), TextColor(TokenInkSoft), NoUnderline(), Hover(TextColor(TokenPaletteInk))}
	footerLinkIconStyle = []ApplyProp{CssFlex(), W(4), H(4), ShrinkBy(Number(0)), TextColor(TokenPaletteInk)}
)
