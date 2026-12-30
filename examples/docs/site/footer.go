package site

// footer closes every page: the brand and a line about gomix, columns of
// links into each part of the site, and the credits.
func footer(pages []DocumentationPage) IsComponent {
	columns := Div().Element().Style(footerColumnsStyle...)
	for _, column := range footerColumns {
		list := Ul().Element().Style(footerListStyle...)
		for _, entry := range column.links {
			list.Children(Li(A(Text(entry.text)).Href(entry.address).Element().Style(footerLinkStyle...)))
		}
		columns.Children(Div(P(Text(column.title)).Element().Style(footerHeadingStyle...), list))
	}
	return Footer(
		Div(
			Div(
				brand(),
				P(Text("Built for the web in Go: typed HTML, utility styles, themes and components, rendered on the server or as a static site.")).Element().Style(footerAboutStyle...),
			).Element().Style(footerBrandStyle...),
			columns,
		).Element().Style(footerInnerStyle...),
		Div(
			Span(Text("MIT licensed. Colours from Radix Colors.")),
			A(Text("Credits")).Href(string(GettingStarted.Path)+"credits").Element().Style(footerLinkStyle...),
		).Element().Style(footerBaseStyle...),
	).Element().Style(footerStyle...)
}

// footerColumn is a titled list of links in the footer.
type footerColumn struct {
	title string
	links []footerLink
}

type footerLink struct{ text, address string }

var footerColumns = []footerColumn{
	{"Learn", []footerLink{
		{"Introduction", string(GettingStarted.Path)},
		{"Quick start", string(GettingStarted.Path) + "quick-start"},
		{"Guides", string(Guides.Path)},
		{"Tutorials", string(Tutorials.Path)},
	}},
	{"Build", []footerLink{
		{"Components", string(Components.Path)},
		{"Icons", string(Icons.Path)},
		{"Addons", string(Addons.Path)},
	}},
	{"Reference", []footerLink{
		{"Packages", string(Reference.Path)},
		{"Source on GitHub", sourceAddress},
		{"Report an issue", sourceAddress + "/issues"},
	}},
}

var (
	footerStyle        = []ApplyProp{Mt(24), BorderT(), BorderColor(TokenEdgeFaint), BgColor(TokenSurfaceSoft)}
	footerInnerStyle   = []ApplyProp{CssGrid(), Gap(10), MaxW(screenWidth), MxAuto(), Px(4), Py(12), Md(Px(8), GridCols(2))}
	footerBrandStyle   = []ApplyProp{CssFlex(), FlexCol(), Gap(3), MaxW(80)}
	footerAboutStyle   = []ApplyProp{TextSm(), TextColor(TokenInkSoft), Leading(6)}
	footerColumnsStyle = []ApplyProp{CssGrid(), GridCols(2), Gap(8), Sm(GridCols(3))}
	footerHeadingStyle = []ApplyProp{TextSm(), FontSemibold(), Mb(3)}
	footerListStyle    = []ApplyProp{ListNone(), M(0), CssP(0), CssFlex(), FlexCol(), Gap(2)}
	footerLinkStyle    = []ApplyProp{TextSm(), TextColor(TokenInkSoft), NoUnderline(), Hover(TextColor(TokenPaletteInk))}
	footerBaseStyle    = []ApplyProp{
		CssFlex(), FlexWrap(), Gap(4), JustifyBetween(), MaxW(screenWidth), MxAuto(), Px(4), Py(6),
		BorderT(), BorderColor(TokenEdgeFaint), TextXs(), TextColor(TokenInkFaint), Md(Px(8)),
	}
)
