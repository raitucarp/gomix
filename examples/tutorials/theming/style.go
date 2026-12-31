package theming

// The page's styles. Every colour is a semantic or palette token, so the
// page follows the reader's light or dark scheme without a single Dark
// variant.
var (
	pageStyle    = []ApplyProp{MinHScreen(), BgColor(TokenSurfaceSoft), TextColor(TokenInk), Px(6), Py(12)}
	columnStyle  = []ApplyProp{MaxW3xl(), MxAuto(), CssFlex(), FlexCol(), Gap(8)}
	titleStyle   = []ApplyProp{Text4xl(), FontBold(), TrackingTight()}
	leadStyle    = []ApplyProp{TextLg(), TextColor(TokenInkSoft)}
	cardStyle    = []ApplyProp{Px(6), Py(6), BgColor(TokenSurfaceCard), Border(), BorderColor(TokenEdge), Rounded(OpenPropsRadius3), Shadow(OpenPropsShadow3)}
	cardTitle    = []ApplyProp{TextLg(), FontSemibold(), Mb(2)}
	mutedText    = []ApplyProp{TextSm(), TextColor(TokenInkSoft), Mb(4)}
	buttonRow    = []ApplyProp{CssFlex(), FlexWrap(), Gap(3)}
	paletteLabel = []ApplyProp{W(20), TextSm(), TextColor(TokenInkSoft)}
	paletteRow   = []ApplyProp{CssFlex(), FlexWrap(), ItemsCenter(), Gap(3)}
)
