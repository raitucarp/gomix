package theming

// The page's styles. Every colour is a semantic or palette token, so the
// page follows the reader's light or dark scheme without a single Dark
// variant.
var (
	pageStyle    = []ApplyProp{MinHScreen(), BgColor(TokenBgSubtle), TextColor(TokenFg), Px(6), Py(12)}
	columnStyle  = []ApplyProp{MaxW3xl(), MxAuto(), CssFlex(), FlexCol(), Gap(8)}
	titleStyle   = []ApplyProp{Text4xl(), FontBold(), TrackingTight()}
	leadStyle    = []ApplyProp{TextLg(), TextColor(TokenFgMuted)}
	cardStyle    = []ApplyProp{Px(6), Py(6), BgColor(TokenBgPanel), Border(), BorderColor(TokenBorder), Rounded(OpenPropsRadius3), Shadow(OpenPropsShadow3)}
	cardTitle    = []ApplyProp{TextLg(), FontSemibold(), Mb(2)}
	mutedText    = []ApplyProp{TextSm(), TextColor(TokenFgMuted), Mb(4)}
	buttonRow    = []ApplyProp{CssFlex(), FlexWrap(), Gap(3)}
	paletteLabel = []ApplyProp{W(20), TextSm(), TextColor(TokenFgMuted)}
	paletteRow   = []ApplyProp{CssFlex(), FlexWrap(), ItemsCenter(), Gap(3)}
)
