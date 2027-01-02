package site

// pageTop is the fragment that scrolls to the top of the document. The
// browser does that for "top" when no element has it as its id, so no
// element may take it: the bar at the top is sticky, and a link to it
// would not scroll at all.
const pageTop = "top"

// footerBase is the footer's last line: the licence and credits on one
// side, the colour scheme toggle and a link back to the top on the other.
func footerBase() IsComponent {
	return Div(
		Span(
			Span(Icon(LuScale()).BeforeParent()).Element().Style(footerBaseIconStyle...),
			Translation(SiteMessages.Licence()),
		).Element().Style(footerBaseItemStyle...),
		Div(
			colorSchemeToggle(),
			A(
				Span(Icon(LuArrowUp()).BeforeParent()).Element().Style(footerBaseIconStyle...),
				Translation(SiteMessages.BackToTop()),
			).Href("#"+pageTop).Element().Style(append(append([]ApplyProp{}, footerBaseItemStyle...), footerBaseLinkStyle...)...),
		).Element().Style(footerBaseEndStyle...),
	).Element().Style(footerBaseStyle...)
}

var (
	footerBaseStyle = []ApplyProp{
		CssFlex(), FlexWrap(), ItemsCenter(), Gap(4), JustifyBetween(), MaxW(screenWidth), MxAuto(), Px(4), Py(4),
		BorderT(), BorderColor(TokenEdgeFaint), TextXs(), TextColor(TokenInkFaint), Md(Px(8)),
	}
	footerBaseItemStyle = []ApplyProp{CssFlex(), ItemsCenter(), Gap(1.5)}
	footerBaseIconStyle = []ApplyProp{CssFlex(), W(3.5), H(3.5), ShrinkBy(Number(0)), Before(W(3.5), H(3.5))}
	footerBaseEndStyle  = []ApplyProp{CssFlex(), ItemsCenter(), Gap(3)}
	footerBaseLinkStyle = []ApplyProp{TextColor(TokenInkSoft), NoUnderline(), Hover(TextColor(TokenPaletteInk))}
)
