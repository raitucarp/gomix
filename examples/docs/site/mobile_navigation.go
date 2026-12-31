package site

// mobileNavigation is the menu of small screens: a drawer with every
// section, each with its icon, and the pages of the current one, whose
// groups fold away as the sidebar's do. The router swaps that list of
// pages, in its own outlet, as it moves between pages.
func mobileNavigation(pages []DocumentationPage, current DocumentationPage) IsComponent {
	sectionLinks := Nav().Element().Aria("label", "Sections").Element().Style(drawerSectionsStyle...)
	for _, section := range sections {
		link := A(
			Span(Icon(sectionIcon(section)).SizeSm()).Element().Style(drawerSectionIconStyle...),
			Text(section.Title),
		).Href(string(section.Path)).Element().Style(drawerSectionLinkStyle...)
		Router(link).CurrentSection()
		if section == current.Section {
			link.Aria("current", "page")
		}
		sectionLinks.Children(link)
	}
	return Div(
		Drawer("site-menu",
			DrawerTrigger(Icon(LuMenu())).Element().Style(menuButtonStyle...),
			DrawerBackdrop(),
			DrawerContent(
				DrawerHeader(DrawerTitle(brand())),
				Router(DrawerBody(
					sectionLinks,
					Router(sectionPages(pages, current.Section, current.Path())).Outlet("menu "+string(current.Section.Path)),
				)).Outlet("menu"),
				DrawerCloseTrigger(),
			),
		).PlacementStart().SizeSm(),
	).Element().Style(mobileNavigationStyle...)
}

var (
	mobileNavigationStyle  = []ApplyProp{Xl(Hidden())}
	menuButtonStyle        = []ApplyProp{CssFlex(), ItemsCenter(), JustifyCenter(), W(9), H(9), RoundedMd(), Hover(BgColor(TokenSurfaceTint))}
	drawerSectionsStyle    = []ApplyProp{CssGrid(), GridCols(2), Gap(1), Mb(6), Pb(6), BorderB(), BorderColor(TokenEdgeFaint)}
	drawerSectionIconStyle = []ApplyProp{CssFlex(), TextColor(TokenPaletteInk)}
	drawerSectionLinkStyle = []ApplyProp{
		CssFlex(), ItemsCenter(), Gap(2), Px(3), Py(2), RoundedMd(), TextSm(), FontMedium(), TextColor(TokenInkSoft), NoUnderline(),
		Hover(BgColor(TokenSurfaceTint)), Aria(SelectorParam("current=page"), TextColor(TokenPaletteInk), BgColor(TokenPaletteSurfaceSoft)),
	}
)
