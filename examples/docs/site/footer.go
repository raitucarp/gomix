package site

// footer closes every page: a way to start, the brand with a line about
// gomix and its project links, columns of links into each part of the
// site, and a bar with the licence, the colour scheme toggle and a way
// back to the top.
func footer(pages []DocumentationPage) IsComponent {
	return Footer(
		footerCall(),
		Div(
			Div(
				brand(),
				P(Text("Built for the web in Go: typed HTML, utility styles, themes and components, rendered on the server or as a static site.")).Element().Style(footerAboutStyle...),
				footerProjectLinks(),
			).Element().Style(footerBrandStyle...),
			footerLinkColumns(),
		).Element().Style(footerInnerStyle...),
		footerBase(),
	).Element().Style(footerStyle...)
}

var (
	footerStyle      = []ApplyProp{Mt(24), BorderT(), BorderColor(TokenEdgeFaint), BgColor(TokenSurfaceSoft)}
	footerInnerStyle = []ApplyProp{CssGrid(), Gap(10), MaxW(screenWidth), MxAuto(), Px(4), Py(12), Md(Px(8)), Lg(GridCols(2))}
	footerBrandStyle = []ApplyProp{CssFlex(), FlexCol(), ItemsStart(), Gap(3), MaxW(96)}
	footerAboutStyle = []ApplyProp{M(0), TextSm(), TextColor(TokenInkSoft), Leading(6)}
)
