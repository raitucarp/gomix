package site

// pager links to the pages before and after this one, in navigation
// order, as cards.
func pager(pages []DocumentationPage, current DocumentationPage) IsComponent {
	bar := Nav().Element().AriaTranslation("label", SiteMessages.PreviousAndNextPages()).Style(pagerStyle...)
	for index, page := range pages {
		if page.Path() != current.Path() {
			continue
		}
		if index > 0 {
			bar.Children(pagerCard(SiteMessages.Previous(), pages[index-1], LuArrowLeft(), false))
		} else {
			bar.Children(Span())
		}
		if index < len(pages)-1 {
			bar.Children(pagerCard(SiteMessages.Next(), pages[index+1], LuArrowRight(), true))
		}
	}
	return bar
}

// pagerCard links to a page, with its direction and section.
func pagerCard(direction LanguagePhrase, page DocumentationPage, arrow IsComponent, next bool) IsComponent {
	style := pagerCardStyle
	if next {
		style = pagerNextCardStyle
	}
	return Motion(A(
		Span(forward(arrow).SizeSm(), Span(Translation(direction), Text(" · "), Translation(page.Section.Title))).Element().Style(pagerLabelStyle(next)...),
		Span(Text(page.Title)).Element().Style(pagerTitleStyle...),
	).Href(string(page.Path())).Element().Style(style...)).HoverLift()
}

// pagerLabelStyle puts the arrow on the side the link goes.
func pagerLabelStyle(next bool) []ApplyProp {
	style := []ApplyProp{CssFlex(), ItemsCenter(), Gap(1.5), TextXs(), TextColor(TokenInkFaint), Mb(1)}
	if next {
		style = append(style, FlexRowReverse(), JustifyStart())
	}
	return style
}

var (
	pagerStyle     = []ApplyProp{CssGrid(), Gap(4), Mt(16), Sm(GridCols(2))}
	pagerCardStyle = []ApplyProp{
		CssFlex(), FlexCol(), Px(5), Py(4), RoundedXl(), Border(), BorderColor(TokenEdgeFaint), BgColor(TokenSurfaceSoft),
		NoUnderline(), TextColor(TokenInk), Hover(BorderColor(TokenPaletteEdge)),
	}
	pagerNextCardStyle = append(append([]ApplyProp{}, pagerCardStyle...), ItemsEnd(), TextRight())
	pagerTitleStyle    = []ApplyProp{FontSemibold(), TextColor(TokenPaletteInk)}
)
