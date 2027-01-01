package site

// header is the bar at the top of every page: the brand, the sections,
// search, the languages, the colour scheme toggle, the source link and,
// on small screens, the menu. page is the page being served and current
// the documentation page it heads; the home page and the missing page
// pass one with only its source file. The bar is solid, so what scrolls
// under it never shows through its links. The router leaves the bar in
// place between pages, swapping only the Code drawer, which shows each
// page's own source, the languages, which link to the page on show, and
// the menu's list of pages.
func header(page *Page, current DocumentationPage, menu *DrawerRootComponent) IsComponent {
	return searchingHeader(page, current, menu, searchModal())
}

// searchingHeader is header around a search the page made, for a page
// that opens the same search from a trigger of its own.
func searchingHeader(page *Page, current DocumentationPage, menu *DrawerRootComponent, search *CommandModalComponent) IsComponent {
	return Header(
		Div(
			Div(menuButton(menu), brand()).Element().Style(headerStartStyle...),
			primaryNavigation(current.Section),
			Div(searchTrigger(search), Router(pageSource(current.SourceFile)).Outlet("source"), Router(languageSwitcher(page)).Outlet("languages"), colorSchemeToggle(), sourceLink()).Element().Style(headerEndStyle...),
		).Element().Style(headerInnerStyle...),
		search,
	).Element().Style(headerStyle...)
}

var (
	headerStyle = []ApplyProp{
		Sticky(), Top(0), Z(30), BorderB(), BorderColor(TokenEdgeFaint),
		BgColor(TokenSurface),
	}
	headerInnerStyle = []ApplyProp{CssFlex(), ItemsCenter(), Gap(4), MaxW(screenWidth), MxAuto(), H(16), Px(4), Md(Px(8))}
	headerStartStyle = []ApplyProp{CssFlex(), ItemsCenter(), Gap(2), ShrinkBy(Number(0))}
	headerEndStyle   = []ApplyProp{CssFlex(), ItemsCenter(), Gap(1), MlAuto(), ShrinkBy(Number(0))}
)
