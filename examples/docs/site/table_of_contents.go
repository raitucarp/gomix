package site

// tableOfContents lists the page's headings beside it on very wide
// screens; tableOfContentsScript marks the one being read.
func tableOfContents(headings []pageHeading) IsComponent {
	aside := Aside().Element().AriaTranslation("label", SiteMessages.OnThisPage()).Style(tableOfContentsStyle...)
	if len(headings) < 2 {
		return aside
	}
	list := Ul().Element().Style(contentsListStyle...)
	list.AddAttributeBool("data-table-of-contents")
	for _, entry := range headings {
		style := contentsLinkStyle
		if entry.level == 3 {
			style = contentsSubLinkStyle
		}
		list.Children(Li(A(entry.words()).Href("#" + entry.id).Element().Style(style...)))
	}
	return aside.Children(
		Div(
			P(Translation(SiteMessages.OnThisPage())).Element().Style(contentsTitleStyle...),
			list,
		).Element().Style(contentsScrollStyle...),
	)
}

var (
	tableOfContentsStyle = []ApplyProp{Hidden(), Xl(Block()), W(56), FlexNone()}
	contentsScrollStyle  = []ApplyProp{Sticky(), Top(16), MaxHScreen(), OverflowYAuto(), Py(10), Pb(24)}
	contentsTitleStyle   = []ApplyProp{TextXs(), FontSemibold(), Uppercase(), TrackingWider(), TextColor(TokenInkFaint), Mb(3)}
	contentsListStyle    = []ApplyProp{ListNone(), M(0), CssP(0), CssFlex(), FlexCol(), Gap(1), BorderL(), BorderColor(TokenEdgeFaint)}
	contentsLinkStyle    = []ApplyProp{
		Block(), Pl(3), Py(1), TextSm(), TextColor(TokenInkSoft), NoUnderline(), BorderL(ValuePx(2)), BorderTransparent(), Ml(-0.5),
		Hover(TextColor(TokenInk)), Aria(SelectorParam("current=location"), TextColor(TokenPaletteInk), BorderColor(TokenPaletteFill)),
	}
	contentsSubLinkStyle = append(append([]ApplyProp{}, contentsLinkStyle...), Pl(6), TextXs())
)
