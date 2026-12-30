package site

// header is the bar at the top of every page: the brand, the sections,
// search, the colour scheme toggle, the source link and, on small screens,
// the menu. current is the page it heads; the home page and the missing
// page pass one with only its source file.
func header(pages []DocumentationPage, current DocumentationPage) IsComponent {
	search := searchModal(pages)
	return Header(
		Div(
			Div(mobileNavigation(pages, current), brand()).Element().Style(headerStartStyle...),
			primaryNavigation(current.Section),
			Div(searchTrigger(search), pageSource(current.SourceFile), colorSchemeToggle(), sourceLink()).Element().Style(headerEndStyle...),
		).Element().Style(headerInnerStyle...),
		search,
	).Element().Style(headerStyle...)
}

var (
	headerStyle = []ApplyProp{
		Sticky(), Top(0), Z(30), BorderB(), BorderColor(TokenEdgeFaint),
		BgColor(TokenSurface), BackdropBlurMd(), Supports(SelectorParam("backdrop-filter:blur(0)"), BgTransparent()),
	}
	headerInnerStyle = []ApplyProp{CssFlex(), ItemsCenter(), Gap(4), MaxW(screenWidth), MxAuto(), H(16), Px(4), Md(Px(8))}
	headerStartStyle = []ApplyProp{CssFlex(), ItemsCenter(), Gap(2), ShrinkBy(Number(0))}
	headerEndStyle   = []ApplyProp{CssFlex(), ItemsCenter(), Gap(1), MlAuto(), ShrinkBy(Number(0))}
)
