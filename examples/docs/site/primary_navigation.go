package site

// primaryNavigation links to each section's first page, marking the
// current section. It shows on wide screens; the menu takes its place on
// small ones.
func primaryNavigation(current SiteSection) IsComponent {
	navigation := Nav().Element().Aria("label", "Sections").Element().Style(primaryNavigationStyle...)
	for _, section := range sections {
		link := A(
			Span(Icon(sectionIcon(section)).SizeInherit()).Element().Style(primaryLinkIconStyle...),
			Text(section.Title),
		).Href(string(section.Path)).Element().Style(primaryLinkStyle...)
		Router(link).CurrentSection()
		if section == current {
			link.Aria("current", "page")
		}
		navigation.Children(link)
	}
	return navigation
}

var (
	primaryNavigationStyle = []ApplyProp{Hidden(), Xl(CssFlex()), ItemsCenter(), Gap(0.5), TextSm(), FontMedium()}
	// Each link leads with its section's icon, the one the sidebar and the
	// menu show. The links sit closer at xl, where the bar is narrowest,
	// so ten icons fit beside the brand and the buttons.
	primaryLinkStyle = []ApplyProp{
		CssFlex(), ItemsCenter(), Gap(1.5), Px(1.5), TwoXl(Px(2.5)), Py(1.5),
		RoundedFull(), TextColor(TokenInkSoft), NoUnderline(), WhitespaceNowrap(),
		Hover(TextColor(TokenInk), BgColor(TokenSurfaceTint)),
		Aria(SelectorParam("current=page"), TextColor(TokenPaletteInk), BgColor(TokenPaletteSurfaceSoft)),
	}
	primaryLinkIconStyle = []ApplyProp{CssFlex(), W(3.5), H(3.5), TextColor(TokenPaletteInk), ShrinkBy(Number(0))}
)
