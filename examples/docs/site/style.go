package site

// Every style of the site's own chrome and prose, in one place. Colours are
// semantic tokens, so the site follows the reader's light or dark scheme.
var (
	frameStyle       = []ApplyProp{MinHScreen(), BgColor(TokenSurface), TextColor(TokenInk)}
	headerStyle      = []ApplyProp{BorderB(), BorderColor(TokenEdge), Sticky(), Top(0), BgColor(TokenSurface), Z(10)}
	headerInnerStyle = []ApplyProp{CssFlex(), ItemsCenter(), JustifyBetween(), MaxW(screenWidth), MxAuto(), Px(8), Py(4)}
	brandStyle       = []ApplyProp{TextXl(), FontBold(), TextColor(TokenInk), NoUnderline()}
	navigationStyle  = []ApplyProp{CssFlex(), Gap(6), TextSm(), OverflowXAuto()}
	navigationLink   = []ApplyProp{
		TextColor(TokenInkSoft), NoUnderline(), WhitespaceNowrap(),
		Hover(TextColor(TokenInk)),
		Aria(SelectorParam("current=page"), TextColor(TokenInk), FontSemibold()),
	}
	bodyStyle         = []ApplyProp{CssFlex(), MaxW(screenWidth), MxAuto()}
	sidebarStyle      = []ApplyProp{W(64), FlexNone(), Px(8), Py(10), BorderR(), BorderColor(TokenEdge), Hidden(), Md(Block())}
	sidebarTitleStyle = []ApplyProp{TextXs(), Uppercase(), TrackingWide(), TextColor(TokenInkSoft), FontSemibold(), Mb(3)}
	sidebarListStyle  = []ApplyProp{ListNone(), CssFlex(), FlexCol(), Gap(1), TextSm()}
	mainStyle         = []ApplyProp{Grow(), Px(8), Py(10), OverflowXAuto()}
	articleStyle      = []ApplyProp{MaxW3xl(), WFull()}
	pagerStyle        = []ApplyProp{CssFlex(), JustifyBetween(), Mt(16), Py(6), BorderT(), BorderColor(TokenEdge), TextSm()}
	footerStyle       = []ApplyProp{TextXs(), TextColor(TokenInkSoft), Mt(6)}

	headlineStyle   = []ApplyProp{Text3xl(), FontBold(), TrackingTight(), Mb(2)}
	leadStyle       = []ApplyProp{TextLg(), TextColor(TokenInkSoft), Mb(8)}
	subheadingStyle = []ApplyProp{TextXl(), FontSemibold(), Mt(10), Mb(3)}
	minorStyle      = []ApplyProp{TextLg(), FontSemibold(), Mt(6), Mb(2)}
	paragraphStyle  = []ApplyProp{Leading(7), Mb(4)}
	bulletsStyle    = []ApplyProp{ListDisc(), Pl(6), Leading(7), Mb(4)}
	noteStyle       = []ApplyProp{TextSm(), TextColor(TokenInkSoft), Px(4), Py(3), Border(), BorderColor(TokenEdge), RoundedMd(), Mb(6)}
	linkStyle       = []ApplyProp{TextColor(TokenPaletteInk)}
	codeBlockStyle  = []ApplyProp{BgColor(TokenSurfaceSoft), Px(4), Py(3), RoundedLg(), OverflowXAuto(), Mb(4), Border(), BorderColor(TokenEdge)}
	codeStyle       = []ApplyProp{FontMono(), TextSm()}
	inlineCodeStyle = []ApplyProp{FontMono(), TextSm(), TextColor(TokenPaletteInk)}
	exampleStyle    = []ApplyProp{Mb(8)}
	exampleTitle    = []ApplyProp{TextSm(), FontSemibold(), TextColor(TokenInkSoft), Mb(2)}
	exampleCanvas   = []ApplyProp{Px(6), Py(6), Border(), BorderColor(TokenEdge), RoundedLg(), Mb(2)}
	tableStyle      = []ApplyProp{WFull(), Mb(6)}
	headCellStyle   = []ApplyProp{Px(3), Py(2), TextXs(), Uppercase(), TrackingWide(), TextColor(TokenInkSoft)}
	rowStyle        = []ApplyProp{BorderT(), BorderColor(TokenEdge)}
	cellStyle       = []ApplyProp{Px(3), Py(2), TextSm()}
	chipStyle       = []ApplyProp{TextSm(), Px(3), Py(1), RoundedMd(), Border(), BorderColor(TokenEdge), TextColor(TokenInkSoft)}
	chipLinkStyle   = []ApplyProp{TextSm(), Px(3), Py(1), RoundedMd(), BgColor(TokenSurfaceTint), TextColor(TokenInk), NoUnderline(), Hover(BgColor(TokenSurfaceStrong))}
	chipListStyle   = []ApplyProp{CssFlex(), FlexWrap(), Gap(2), Mb(4)}
)

// screenWidth is the widest the site gets, in spacing units.
const screenWidth = 360
