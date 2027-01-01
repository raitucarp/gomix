package site

// sidebar lists the pages of the current section, gathered under their
// groups: beside the page on wide screens, and in the site's menu on small
// ones.
func sidebar(pages []DocumentationPage, current DocumentationPage) IsComponent {
	return Aside(
		Div(
			P(
				Span(Icon(sectionIcon(current.Section)).SizeSm()).Element().Style(sidebarTitleIconStyle...),
				Translation(current.Section.Title),
			).Element().Style(sidebarTitleStyle...),
			sectionPages(pages, current.Section, current.Path()),
		).Element().Style(sidebarScrollStyle...),
	).Element().AriaTranslation("label", current.Section.Title).Style(sidebarStyle...)
}

// sectionPages lists a section's pages, those without a group first and
// then each group under a heading that folds it away, marking the page at
// currentPath.
func sectionPages(pages []DocumentationPage, section SiteSection, currentPath LocationPath) IsComponent {
	list := Div().Element().Style(sectionPagesStyle...)
	var groups []*PageGroup
	byGroup := map[*PageGroup][]DocumentationPage{}
	for _, page := range pagesIn(pages, section) {
		if _, seen := byGroup[page.Group]; !seen && page.Group != nil {
			groups = append(groups, page.Group)
		}
		byGroup[page.Group] = append(byGroup[page.Group], page)
	}
	if ungrouped := byGroup[nil]; len(ungrouped) > 0 {
		list.Children(pageLinks(ungrouped, currentPath))
	}
	for _, group := range groups {
		list.Children(pageGroup(group, byGroup[group], currentPath))
	}
	return list
}

// pageLinks is a list of links to pages, each named by its sidebar
// label. A link whose label is shorter than its page's title carries the
// title as a tooltip.
func pageLinks(pages []DocumentationPage, currentPath LocationPath) *HtmlElement {
	list := Ul().Element().Style(pageLinksStyle...)
	for _, page := range pages {
		label := page.sidebarLabel()
		link := A(Text(label)).Href(string(page.Path())).Element().Style(pageLinkStyle...)
		if page.Icon != nil {
			link = A(
				Span(Icon(page.Icon()).SizeSm()).Element().Style(pageLinkIconStyle...),
				Span(Text(label)).Element().Style(pageLinkTitleStyle...),
			).Href(string(page.Path())).Element().Style(append(pageLinkStyle, pageLinkWithIconStyle...)...)
		}
		Router(link).CurrentPage()
		if label != page.Title {
			link.AddAttribute("title", page.Title)
		}
		if page.Path() == currentPath {
			link.Aria("current", "page")
		}
		list.Children(Li(link))
	}
	return list
}

var (
	// In the drawer of small screens the sidebar fills the drawer, which
	// scrolls; beside the page it keeps its width and scrolls on its own.
	sidebarStyle          = []ApplyProp{Lg(W(60), FlexNone())}
	sidebarScrollStyle    = []ApplyProp{Lg(Sticky(), Top(16), MaxHScreen(), OverflowYAuto(), Py(10), Pr(2), Pb(24))}
	sidebarTitleStyle     = []ApplyProp{CssFlex(), ItemsCenter(), Gap(2.5), Px(2), TextSm(), FontSemibold(), TextColor(TokenInk), Mb(3)}
	sidebarTitleIconStyle = []ApplyProp{
		CssFlex(), ItemsCenter(), JustifyCenter(), W(7), H(7), RoundedLg(), TextColor(TokenPaletteOnFill), BgColor(TokenPaletteFill),
	}
	sectionPagesStyle     = []ApplyProp{CssFlex(), FlexCol()}
	pageLinksStyle        = []ApplyProp{ListNone(), M(0), CssP(0), CssFlex(), FlexCol(), Gap(0.5), Mb(2)}
	pageLinkWithIconStyle = []ApplyProp{CssFlex(), ItemsCenter(), Gap(2.5)}
	pageLinkIconStyle     = []ApplyProp{
		CssFlex(), FlexNone(), TextColor(TokenInkFaint), Opacity(Number(0.9)),
		In(SelectorParam("[aria-current=page]"), TextColor(TokenPaletteInk)),
	}
	pageLinkTitleStyle = []ApplyProp{MinW(0), Truncate()}
	pageLinkStyle      = []ApplyProp{
		Block(), Px(3), Py(1.5), RoundedMd(), TextSm(), TextColor(TokenInkSoft), NoUnderline(),
		BorderL(ValuePx(2)), BorderTransparent(), Hover(TextColor(TokenInk), BgColor(TokenSurfaceSoft)),
		Aria(SelectorParam("current=page"), TextColor(TokenPaletteInk), BgColor(TokenPaletteSurfaceSoft), FontMedium()),
	}
)
