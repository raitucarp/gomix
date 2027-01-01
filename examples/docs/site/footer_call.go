package site

// footerCall is the band at the top of the footer: the way to start, with
// the command that adds gomix to a module.
func footerCall() IsComponent {
	return Div(
		Div(
			Div(
				P(Translation(SiteMessages.FirstPageInFiveMinutes())).Element().Style(footerCallTitleStyle...),
				installCommand(),
			).Element().Style(footerCallWordsStyle...),
			Button(Translation(SiteMessages.QuickStart()), forward(LuArrowRight())).
				AsLink(string(GettingStarted.Path)+"quick-start").VariantSolid(),
		).Element().Style(footerCallInnerStyle...),
	).Element().Style(footerCallStyle...)
}

var (
	footerCallStyle      = []ApplyProp{BorderB(), BorderColor(TokenEdgeFaint), BgColor(TokenPaletteSurfaceSoft)}
	footerCallInnerStyle = []ApplyProp{CssFlex(), FlexWrap(), ItemsCenter(), JustifyBetween(), Gap(6), MaxW(screenWidth), MxAuto(), Px(4), Py(8), Md(Px(8))}
	footerCallWordsStyle = []ApplyProp{CssFlex(), FlexCol(), ItemsStart(), Gap(3), MinW(0), MaxWFull()}
	footerCallTitleStyle = []ApplyProp{M(0), TextXl(), FontBold(), TrackingTight(), TextColor(TokenInk), TextBalance()}
)
