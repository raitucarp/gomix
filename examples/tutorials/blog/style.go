package blog

// The blog's styles, in one place. Colours are semantic tokens, so the blog
// follows the reader's light or dark scheme.
var (
	pageStyle      = []ApplyProp{MinHScreen(), BgColor(TokenSurface), TextColor(TokenInk)}
	columnStyle    = []ApplyProp{MaxW2xl(), MxAuto(), Px(6)}
	headerStyle    = []ApplyProp{CssFlex(), ItemsCenter(), JustifyBetween(), Py(6), BorderB(), BorderColor(TokenEdge)}
	brandStyle     = []ApplyProp{TextXl(), FontBold(), TextColor(TokenInk), NoUnderline()}
	navigationLink = []ApplyProp{TextSm(), TextColor(TokenInkSoft), NoUnderline(), Hover(TextColor(TokenInk))}
	mainStyle      = []ApplyProp{Py(10)}
	footerStyle    = []ApplyProp{Py(8), BorderT(), BorderColor(TokenEdge), TextSm(), TextColor(TokenInkSoft)}

	titleStyle     = []ApplyProp{Text3xl(), FontBold(), TrackingTight(), Mb(2)}
	dateStyle      = []ApplyProp{TextSm(), TextColor(TokenInkSoft), Mb(8)}
	paragraphStyle = []ApplyProp{Leading(7), Mb(5)}
	cardStyle      = []ApplyProp{Block(), Px(5), Py(4), Mb(4), RoundedLg(), Border(), BorderColor(TokenEdge), NoUnderline(), TextColor(TokenInk), Hover(BorderColor(TokenEdgeStrong), BgColor(TokenSurfaceSoft))}
	cardTitleStyle = []ApplyProp{TextLg(), FontSemibold()}
	cardTextStyle  = []ApplyProp{TextSm(), TextColor(TokenInkSoft), Mt(1)}
)
