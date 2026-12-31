package site

// mobileNavigation is the menu of small screens: a drawer with every
// section, each with its icon, under the headings of the bar's groups, and
// the pages of the current one, whose groups fold away as the sidebar's
// do. The router swaps that list of pages, in its own outlet, as it moves
// between pages.
func mobileNavigation(pages []DocumentationPage, current DocumentationPage) IsComponent {
	sectionLinks := Nav().Element().Aria("label", "Sections").Element().Style(drawerSectionsStyle...)
	for _, group := range navigationGroups {
		lone := len(group.Sections) == 1
		if !lone {
			sectionLinks.Children(P(Text(group.Title)).Element().Style(drawerGroupTitleStyle...))
		}
		for _, section := range group.Sections {
			link := A(
				Span(Icon(sectionIcon(section)).SizeSm()).Element().Style(drawerSectionIconStyle...),
				Text(section.Title),
			).Href(string(section.Path)).Element().Style(drawerSectionLinkStyle...)
			if lone {
				// A group of one has no heading, so space sets it apart.
				link.Style(drawerLoneSectionStyle...)
			}
			Router(link).CurrentSection()
			if section == current.Section {
				link.Aria("current", "page")
			}
			sectionLinks.Children(link)
		}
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
	mobileNavigationStyle  = []ApplyProp{Lg(Hidden())}
	menuButtonStyle        = []ApplyProp{CssFlex(), ItemsCenter(), JustifyCenter(), W(9), H(9), RoundedMd(), Hover(BgColor(TokenSurfaceTint))}
	drawerSectionsStyle    = []ApplyProp{CssGrid(), GridCols(2), Gap(1), Mb(6), Pb(6), BorderB(), BorderColor(TokenEdgeFaint)}
	drawerSectionIconStyle = []ApplyProp{CssFlex(), TextColor(TokenPaletteInk)}
	drawerLoneSectionStyle = []ApplyProp{Mt(3)}
	// A group's title spans both columns, over its sections.
	drawerGroupTitleStyle = []ApplyProp{
		ColSpanFull(), M(0), Mt(3), FirstOfType(Mt(0)), Px(3), Pb(1), TextXs(), FontSemibold(), Uppercase(), TrackingWide(), TextColor(TokenInkFaint),
	}
	drawerSectionLinkStyle = []ApplyProp{
		CssFlex(), ItemsCenter(), Gap(2), Px(3), Py(2), RoundedMd(), TextSm(), FontMedium(), TextColor(TokenInkSoft), NoUnderline(),
		Hover(BgColor(TokenSurfaceTint)), Aria(SelectorParam("current=page"), TextColor(TokenPaletteInk), BgColor(TokenPaletteSurfaceSoft)),
	}
)
