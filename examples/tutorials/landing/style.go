package landing

// The landing page's styles, in one place. Sizes grow at the Md
// breakpoint, so the page reads well on a phone and on a desktop.
var (
	pageStyle      = []ApplyProp{MinHScreen(), BgColor(TokenSurface), TextColor(TokenInk)}
	sectionStyle   = []ApplyProp{MaxW5xl(), MxAuto(), Px(6), Py(16), Md(Py(24))}
	eyebrowStyle   = []ApplyProp{TextSm(), FontSemibold(), Uppercase(), TrackingWide(), TextColor(TokenPaletteInk), Mb(3)}
	heroTitle      = []ApplyProp{Text4xl(), FontBold(), TrackingTight(), Mb(5), Md(Text6xl())}
	heroText       = []ApplyProp{TextLg(), TextColor(TokenInkSoft), MaxW2xl(), Mb(8), Md(TextXl())}
	actionsStyle   = []ApplyProp{CssFlex(), FlexWrap(), Gap(3)}
	primaryLink    = []ApplyProp{Px(5), Py(3), RoundedMd(), FontSemibold(), NoUnderline(), BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill), Hover(BgColor(TokenPaletteFillHover))}
	secondaryLink  = []ApplyProp{Px(5), Py(3), RoundedMd(), FontSemibold(), NoUnderline(), Border(), BorderColor(TokenEdge), TextColor(TokenInk), Hover(BgColor(TokenSurfaceSoft))}
	headingStyle   = []ApplyProp{Text3xl(), FontBold(), TrackingTight(), Mb(10), Md(Text4xl())}
	gridStyle      = []ApplyProp{CssGrid(), Gap(6), Md(GridCols(3))}
	featureStyle   = []ApplyProp{CssFlex(), FlexCol(), Gap(3)}
	featureIcon    = []ApplyProp{W(10), H(10), Px(2), Py(2), RoundedLg(), BgColor(TokenPaletteSurfaceSoft), TextColor(TokenPaletteInk)}
	featureTitle   = []ApplyProp{TextLg(), FontSemibold()}
	mutedText      = []ApplyProp{TextColor(TokenInkSoft), Leading(7)}
	planStyle      = []ApplyProp{CssFlex(), FlexCol(), Gap(4), Px(6), Py(8), RoundedXl(), Border(), BorderColor(TokenEdge), BgColor(TokenSurfaceCard)}
	featuredPlan   = []ApplyProp{CssFlex(), FlexCol(), Gap(4), Px(6), Py(8), RoundedXl(), Border(), BorderColor(TokenPaletteFill), BgColor(TokenPaletteSurfaceSoft)}
	planName       = []ApplyProp{TextLg(), FontSemibold()}
	planPrice      = []ApplyProp{Text4xl(), FontBold()}
	planPoints     = []ApplyProp{ListDisc(), Pl(5), CssFlex(), FlexCol(), Gap(2), TextSm(), TextColor(TokenInkSoft)}
	questionsStyle = []ApplyProp{MaxW3xl()}
	footerStyle    = []ApplyProp{BorderT(), BorderColor(TokenEdge), Py(10), TextSm(), TextColor(TokenInkSoft), TextCenter()}
)
