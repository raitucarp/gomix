package site

// mobileNavigation is the menu of small screens: a drawer with every
// section and the pages of the current one.
func mobileNavigation(pages []DocumentationPage, current SiteSection) IsComponent {
	sectionLinks := Nav().Element().Aria("label", "Sections").Element().Style(drawerSectionsStyle...)
	for _, section := range sections {
		link := A(Text(section.Title)).Href(string(section.Path)).Element().Style(drawerSectionLinkStyle...)
		if section == current {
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
				DrawerBody(sectionLinks, sectionPages(pages, current, "")),
				DrawerCloseTrigger(),
			),
		).PlacementStart().SizeSm(),
	).Element().Style(mobileNavigationStyle...)
}

var (
	mobileNavigationStyle  = []ApplyProp{Lg(Hidden())}
	menuButtonStyle        = []ApplyProp{CssFlex(), ItemsCenter(), JustifyCenter(), W(9), H(9), RoundedMd(), Hover(BgColor(TokenSurfaceTint))}
	drawerSectionsStyle    = []ApplyProp{CssGrid(), GridCols(2), Gap(1), Mb(6), Pb(6), BorderB(), BorderColor(TokenEdgeFaint)}
	drawerSectionLinkStyle = []ApplyProp{
		Px(3), Py(2), RoundedMd(), TextSm(), FontMedium(), TextColor(TokenInkSoft), NoUnderline(),
		Hover(BgColor(TokenSurfaceTint)), Aria(SelectorParam("current=page"), TextColor(TokenPaletteInk), BgColor(TokenPaletteSurfaceSoft)),
	}
)
