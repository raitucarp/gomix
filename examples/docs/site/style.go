package site

// Every style of the site's own chrome and prose, in one place. Colours are
// semantic tokens, so the site follows the reader's light or dark scheme.
var (
	frameStyle       = []ApplyProp{MinHScreen(), BgColor(TokenBg), TextColor(TokenFg)}
	headerStyle      = []ApplyProp{BorderB(), BorderColor(TokenBorder), Sticky(), Top(0), BgColor(TokenBg), Z(10)}
	headerInnerStyle = []ApplyProp{CssFlex(), ItemsCenter(), JustifyBetween(), MaxW(screenWidth), MxAuto(), Px(8), Py(4)}
	brandStyle       = []ApplyProp{TextXl(), FontBold(), TextColor(TokenFg), NoUnderline()}
	navigationStyle  = []ApplyProp{CssFlex(), Gap(6), TextSm(), OverflowXAuto()}
	navigationLink   = []ApplyProp{
		TextColor(TokenFgMuted), NoUnderline(), WhitespaceNowrap(),
		Hover(TextColor(TokenFg)),
		Aria(SelectorParam("current=page"), TextColor(TokenFg), FontSemibold()),
	}
	bodyStyle         = []ApplyProp{CssFlex(), MaxW(screenWidth), MxAuto()}
	sidebarStyle      = []ApplyProp{W(64), FlexNone(), Px(8), Py(10), BorderR(), BorderColor(TokenBorder), Hidden(), Md(Block())}
	sidebarTitleStyle = []ApplyProp{TextXs(), Uppercase(), TrackingWide(), TextColor(TokenFgMuted), FontSemibold(), Mb(3)}
	sidebarListStyle  = []ApplyProp{ListNone(), CssFlex(), FlexCol(), Gap(1), TextSm()}
	mainStyle         = []ApplyProp{Grow(), Px(8), Py(10), OverflowXAuto()}
	articleStyle      = []ApplyProp{MaxW3xl(), WFull()}
	pagerStyle        = []ApplyProp{CssFlex(), JustifyBetween(), Mt(16), Py(6), BorderT(), BorderColor(TokenBorder), TextSm()}
	footerStyle       = []ApplyProp{TextXs(), TextColor(TokenFgMuted), Mt(6)}

	headlineStyle   = []ApplyProp{Text3xl(), FontBold(), TrackingTight(), Mb(2)}
	leadStyle       = []ApplyProp{TextLg(), TextColor(TokenFgMuted), Mb(8)}
	subheadingStyle = []ApplyProp{TextXl(), FontSemibold(), Mt(10), Mb(3)}
	minorStyle      = []ApplyProp{TextLg(), FontSemibold(), Mt(6), Mb(2)}
	paragraphStyle  = []ApplyProp{Leading(7), Mb(4)}
	bulletsStyle    = []ApplyProp{ListDisc(), Pl(6), Leading(7), Mb(4)}
	noteStyle       = []ApplyProp{TextSm(), TextColor(TokenFgMuted), Px(4), Py(3), Border(), BorderColor(TokenBorder), RoundedMd(), Mb(6)}
	linkStyle       = []ApplyProp{TextColor(TokenPaletteFg)}
	codeBlockStyle  = []ApplyProp{BgColor(TokenBgSubtle), Px(4), Py(3), RoundedLg(), OverflowXAuto(), Mb(4), Border(), BorderColor(TokenBorder)}
	codeStyle       = []ApplyProp{FontMono(), TextSm()}
	inlineCodeStyle = []ApplyProp{FontMono(), TextSm(), TextColor(TokenPaletteFg)}
	exampleStyle    = []ApplyProp{Mb(8)}
	exampleTitle    = []ApplyProp{TextSm(), FontSemibold(), TextColor(TokenFgMuted), Mb(2)}
	exampleCanvas   = []ApplyProp{Px(6), Py(6), Border(), BorderColor(TokenBorder), RoundedLg(), Mb(2)}
	tableStyle      = []ApplyProp{WFull(), Mb(6)}
	headCellStyle   = []ApplyProp{Px(3), Py(2), TextXs(), Uppercase(), TrackingWide(), TextColor(TokenFgMuted)}
	rowStyle        = []ApplyProp{BorderT(), BorderColor(TokenBorder)}
	cellStyle       = []ApplyProp{Px(3), Py(2), TextSm()}
	chipStyle       = []ApplyProp{TextSm(), Px(3), Py(1), RoundedMd(), Border(), BorderColor(TokenBorder), TextColor(TokenFgMuted)}
	chipLinkStyle   = []ApplyProp{TextSm(), Px(3), Py(1), RoundedMd(), BgColor(TokenBgMuted), TextColor(TokenFg), NoUnderline(), Hover(BgColor(TokenBgEmphasized))}
	chipListStyle   = []ApplyProp{CssFlex(), FlexWrap(), Gap(2), Mb(4)}
)

// screenWidth is the widest the site gets, in spacing units.
const screenWidth = 360
