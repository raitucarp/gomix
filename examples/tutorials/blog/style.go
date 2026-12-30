package blog

// The blog's styles, in one place. Colours are semantic tokens, so the blog
// follows the reader's light or dark scheme.
var (
	pageStyle      = []ApplyProp{MinHScreen(), BgColor(TokenBg), TextColor(TokenFg)}
	columnStyle    = []ApplyProp{MaxW2xl(), MxAuto(), Px(6)}
	headerStyle    = []ApplyProp{CssFlex(), ItemsCenter(), JustifyBetween(), Py(6), BorderB(), BorderColor(TokenBorder)}
	brandStyle     = []ApplyProp{TextXl(), FontBold(), TextColor(TokenFg), NoUnderline()}
	navigationLink = []ApplyProp{TextSm(), TextColor(TokenFgMuted), NoUnderline(), Hover(TextColor(TokenFg))}
	mainStyle      = []ApplyProp{Py(10)}
	footerStyle    = []ApplyProp{Py(8), BorderT(), BorderColor(TokenBorder), TextSm(), TextColor(TokenFgMuted)}

	titleStyle     = []ApplyProp{Text3xl(), FontBold(), TrackingTight(), Mb(2)}
	dateStyle      = []ApplyProp{TextSm(), TextColor(TokenFgMuted), Mb(8)}
	paragraphStyle = []ApplyProp{Leading(7), Mb(5)}
	cardStyle      = []ApplyProp{Block(), Px(5), Py(4), Mb(4), RoundedLg(), Border(), BorderColor(TokenBorder), NoUnderline(), TextColor(TokenFg), Hover(BorderColor(TokenBorderEmphasized), BgColor(TokenBgSubtle))}
	cardTitleStyle = []ApplyProp{TextLg(), FontSemibold()}
	cardTextStyle  = []ApplyProp{TextSm(), TextColor(TokenFgMuted), Mt(1)}
)
