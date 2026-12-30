package dashboard

// The dashboard's styles, in one place.
var (
	pageStyle       = []ApplyProp{MinHScreen(), CssFlex(), BgColor(TokenSurfaceSoft), TextColor(TokenInk)}
	sidebarStyle    = []ApplyProp{W(56), FlexNone(), Px(6), Py(8), BgColor(TokenSurface), BorderR(), BorderColor(TokenEdge), Hidden(), Md(Block())}
	brandStyle      = []ApplyProp{TextLg(), FontBold(), Mb(8)}
	menuStyle       = []ApplyProp{ListNone(), CssFlex(), FlexCol(), Gap(1), TextSm()}
	menuLinkStyle   = []ApplyProp{Block(), Px(3), Py(2), RoundedMd(), TextColor(TokenInkSoft), NoUnderline(), Hover(BgColor(TokenSurfaceTint), TextColor(TokenInk))}
	mainStyle       = []ApplyProp{Grow(), Px(6), Py(8), Md(Px(10))}
	headingStyle    = []ApplyProp{Text2xl(), FontBold(), Mb(6)}
	statGridStyle   = []ApplyProp{CssGrid(), Gap(4), Mb(8), Md(GridCols(3))}
	panelGridStyle  = []ApplyProp{CssGrid(), Gap(6), Lg(GridCols(2))}
	panelStyle      = []ApplyProp{Px(6), Py(5), BgColor(TokenSurfaceCard), Border(), BorderColor(TokenEdge), RoundedLg()}
	panelTitleStyle = []ApplyProp{TextBase(), FontSemibold(), Mb(4)}
	statLabelStyle  = []ApplyProp{TextSm(), TextColor(TokenInkSoft)}
	statValueStyle  = []ApplyProp{Text3xl(), FontBold(), Mt(1)}
	risingStyle     = []ApplyProp{TextSm(), Mt(2), TextColor(TokenInkSuccess)}
	fallingStyle    = []ApplyProp{TextSm(), Mt(2), TextColor(TokenInkError)}
	tableStyle      = []ApplyProp{WFull(), TextSm()}
	headCellStyle   = []ApplyProp{Py(2), TextLeft(), TextXs(), Uppercase(), TrackingWide(), TextColor(TokenInkSoft)}
	cellStyle       = []ApplyProp{Py(3), BorderT(), BorderColor(TokenEdgeFaint)}
	badgeStyle      = []ApplyProp{Px(2), Py(1), RoundedMd(), TextXs(), FontMedium(), BgColor(TokenPaletteSurfaceSoft), TextColor(TokenPaletteInk)}
	formStyle       = []ApplyProp{CssFlex(), FlexCol(), Gap(4)}
	fieldStyle      = []ApplyProp{CssFlex(), FlexCol(), Gap(1), TextSm(), FontMedium()}
	inputStyle      = []ApplyProp{Px(3), Py(2), RoundedMd(), Border(), BorderColor(TokenEdge), BgColor(TokenSurface), TextColor(TokenInk), FontNormal()}
	buttonStyle     = []ApplyProp{Px(4), Py(2), RoundedMd(), FontMedium(), TextSm(), CursorPointer(), BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill), Hover(BgColor(TokenPaletteFillHover))}
)
