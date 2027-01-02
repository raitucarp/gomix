package site

// siteMenu is the site's navigation: every section, each with its icon,
// under the headings of the bar's groups, and the pages of the current
// section, whose groups fold away. On wide screens the pages stand beside
// the page, as its sidebar, and the sections are in the bar; on small
// screens both open in a drawer from the bar's menu button. The drawer is
// docked, so a page holds its navigation once for every screen. Place it
// in the part of the page the router swaps, as the pages it lists change
// with the section.
func siteMenu(pages []DocumentationPage, current DocumentationPage) *DrawerRootComponent {
	body := []IsComponent{sectionLinks(current)}
	if current.Section.Path != "" {
		body = append(body, sidebar(pages, current))
	}
	return Drawer(siteMenuId,
		DrawerBackdrop(),
		DrawerContent(
			DrawerHeader(DrawerTitle(brand())),
			DrawerBody(body...),
			DrawerCloseTrigger(),
		),
	).PlacementStart().SizeSm().DockLg()
}

// siteMenuId is the id of the site's navigation drawer.
const siteMenuId = "site-menu"

// menuButton opens the site's navigation on small screens.
func menuButton(menu *DrawerRootComponent) IsComponent {
	return DrawerTrigger(Icon(LuMenu()).FromStylesheet()).Opens(menu).Element().AriaLabelTranslation(SiteMessages.Menu()).Style(menuButtonStyle...)
}

// sectionLinks are the sections, each with its icon, under the headings of
// the bar's groups, for small screens, where the bar has no room for them.
func sectionLinks(current DocumentationPage) IsComponent {
	links := Nav().Element().AriaLabelTranslation(SiteMessages.Sections()).Style(drawerSectionsStyle...)
	for _, group := range navigationGroups {
		lone := len(group.Sections) == 1
		if !lone {
			links.Children(P(Translation(group.Title)).Element().Style(drawerGroupTitleStyle...))
		}
		for _, section := range group.Sections {
			link := A(
				Span(Icon(sectionIcon(section)).BeforeParent()).Element().Style(drawerSectionIconStyle...),
				Translation(section.Title),
			).Href(string(section.Path)).Element().Style(drawerSectionLinkStyle...)
			if lone {
				// A group of one has no heading, so space sets it apart.
				link.Style(drawerLoneSectionStyle...)
			}
			Router(link).CurrentSection()
			if section == current.Section {
				link.AriaCurrentPage()
			}
			links.Children(link)
		}
	}
	return links
}

var (
	// The drawer's trigger lays itself out, and hides where the drawer
	// docks, so the bar's button only sets its size.
	menuButtonStyle        = []ApplyProp{W(9), H(9), RoundedMd(), Hover(BgColor(TokenSurfaceTint))}
	drawerSectionsStyle    = []ApplyProp{CssGrid(), GridCols(2), Gap(1), Mb(6), Pb(6), BorderB(), BorderColor(TokenEdgeFaint), Lg(Hidden())}
	drawerSectionIconStyle = []ApplyProp{CssFlex(), TextColor(TokenPaletteInk), Before(W(4), H(4))}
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
