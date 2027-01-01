package site

// primaryNavigation is the bar's menu of sections, in their groups: a
// group of several opens a panel of its sections, each with its icon and
// tagline, and a group of one is a link. The current section is marked,
// and so is its group's button, so the bar shows where the reader is with
// its panels shut; the router keeps both marks as it moves between pages.
// It shows on wide screens; the menu takes its place on small ones.
func primaryNavigation(current SiteSection) IsComponent {
	var items []*NavigationMenuItemComponent
	for _, group := range navigationGroups {
		if len(group.Sections) == 1 {
			items = append(items, NavigationMenuItem(group.Name, sectionMenuLink(group.Sections[0], current, Translation(group.Title))))
			continue
		}
		trigger := NavigationMenuTrigger(Translation(group.Title))
		Router(trigger).CurrentUnder(group.addresses()...)
		if group.holds(current) {
			trigger.Current()
		}
		links := Div().Element().Style(panelLinksStyle...)
		if len(group.Sections) > panelColumnLength {
			links.Style(panelTwoColumnsStyle...)
		}
		for _, section := range group.Sections {
			links.Children(sectionMenuLink(section, current, sectionMenuEntry(section)))
		}
		items = append(items, NavigationMenuItem(group.Name, trigger, NavigationMenuContent(links)))
	}
	menu := NavigationMenu(items...).LabelTranslation(SiteMessages.Sections())
	menu.Element().Style(primaryNavigationStyle...)
	return menu
}

// sectionMenuLink links to a section, marked current on its pages.
func sectionMenuLink(section, current SiteSection, children ...IsComponent) *NavigationMenuLinkComponent {
	link := NavigationMenuLink(string(section.Path), children...)
	Router(link).CurrentSection()
	if section == current {
		link.Current()
	}
	return link
}

// sectionMenuEntry is a section in a panel: its icon, its title and its
// tagline.
func sectionMenuEntry(section SiteSection) IsComponent {
	return Div(
		Span(Icon(sectionIcon(section)).SizeSm()).Element().Aria("hidden", "true").Element().Style(panelIconStyle...),
		Div(
			Span(Translation(section.Title)).Element().Style(panelTitleStyle...),
			Span(Translation(section.Tagline)).Element().Style(panelTaglineStyle...),
		).Element().Style(panelTextStyle...),
	).Element().Style(panelEntryStyle...)
}

// panelColumnLength is the most sections a panel lists in one column.
const panelColumnLength = 4

var (
	primaryNavigationStyle = []ApplyProp{Hidden(), Lg(CssFlex())}
	panelLinksStyle        = []ApplyProp{CssGrid(), Gap(1), W(72)}
	panelTwoColumnsStyle   = []ApplyProp{GridCols(2), W(144)}
	panelEntryStyle        = []ApplyProp{CssFlex(), ItemsStart(), Gap(3), Py(0.5)}
	panelIconStyle         = []ApplyProp{
		CssFlex(), ItemsCenter(), JustifyCenter(), W(8), H(8), ShrinkBy(Number(0)), RoundedMd(),
		TextColor(TokenPaletteInk), BgColor(TokenPaletteSurfaceSoft),
	}
	panelTextStyle    = []ApplyProp{CssFlex(), FlexCol(), Gap(0.5), MinW(0)}
	panelTitleStyle   = []ApplyProp{TextSm(), FontMedium(), TextColor(TokenInk)}
	panelTaglineStyle = []ApplyProp{TextXs(), FontNormal(), TextColor(TokenInkSoft), Leading(4)}
)
