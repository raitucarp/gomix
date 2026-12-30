package site

// primaryNavigation links to each section's first page, marking the
// current section. It shows on wide screens; the menu takes its place on
// small ones.
func primaryNavigation(current SiteSection) IsComponent {
	navigation := Nav().Element().Aria("label", "Sections").Element().Style(primaryNavigationStyle...)
	for _, section := range sections {
		link := A(Text(section.Title)).Href(string(section.Path)).Element().Style(primaryLinkStyle...)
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
	primaryLinkStyle       = []ApplyProp{
		Px(2.5), Py(1.5), RoundedFull(), TextColor(TokenInkSoft), NoUnderline(), WhitespaceNowrap(),
		Hover(TextColor(TokenInk), BgColor(TokenSurfaceTint)),
		Aria(SelectorParam("current=page"), TextColor(TokenPaletteInk), BgColor(TokenPaletteSurfaceSoft)),
	}
)
