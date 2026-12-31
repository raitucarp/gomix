package site

// The styles of the prose blocks pages are written in. Colours are
// semantic and palette tokens, so the prose follows the reader's light or
// dark scheme. Each part of the site's chrome keeps its styles in its own
// file.
var (
	headlineStyle   = []ApplyProp{Text4xl(), FontExtraBold(), TrackingTight(), Mb(3), TextBalance(), WrapAnywhere()}
	leadStyle       = []ApplyProp{TextXl(), TextColor(TokenInkSoft), Leading(8), Mb(10), TextPretty()}
	subheadingStyle = []ApplyProp{Text2xl(), FontBold(), TrackingTight(), Mt(14), Mb(4), ScrollMt(24)}
	minorStyle      = []ApplyProp{TextLg(), FontSemibold(), Mt(8), Mb(3), ScrollMt(24)}
	paragraphStyle  = []ApplyProp{Leading(7), Mb(5), TextPretty()}
	bulletsStyle    = []ApplyProp{ListDisc(), Pl(6), Leading(7), Mb(5), CssFlex(), FlexCol(), Gap(1.5)}
	noteStyle       = []ApplyProp{
		TextSm(), Leading(6), Px(5), Py(4), Mb(6), RoundedLg(), BorderL(ValuePx(4)),
		BorderColor(TokenPaletteFill), BgColor(TokenPaletteSurfaceSoft), TextColor(TokenInk),
	}
	linkStyle       = []ApplyProp{TextColor(TokenPaletteInk), FontMedium(), UnderlineOffset(4), Hover(Underline())}
	inlineCodeStyle = []ApplyProp{FontMono(), Px(1.5), Py(0.5), RoundedMd(), BgColor(TokenSurfaceTint), TextColor(TokenInk)}
	tableStyle      = []ApplyProp{WFull(), Mb(8), TextLeft(), BorderCollapse()}
	headCellStyle   = []ApplyProp{Px(3), Py(2.5), TextXs(), FontSemibold(), Uppercase(), TrackingWider(), TextColor(TokenInkFaint), BorderB(), BorderColor(TokenEdge)}
	rowStyle        = []ApplyProp{BorderB(), BorderColor(TokenEdgeFaint), Hover(BgColor(TokenSurfaceSoft))}
	cellStyle       = []ApplyProp{Px(3), Py(2.5), TextSm(), AlignTop()}
)
