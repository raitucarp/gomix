package designsystem

func beaconExport() IsComponent {
	beacon := DesignSystem("Beacon",
		DesignSettings(ThemeRadiusMd(Rem(0.875))),
		DesignTextStyle("title", Rem(1.75), DesignWeight(700), DesignLineHeight(1.15)),
		DesignRole(TokenInk, DesignLightDark("#1c1917", "#fef3c7")),
	)
	tokens, err := beacon.Tokens()
	if err != nil {
		return Text(err.Error())
	}
	return CodeFile("beacon.tokens.json", string(tokens))
}

func lanternImport() IsComponent {
	lantern := DesignSystem("Lantern", DesignTokens(lanternTokens))
	return lantern.Apply(Div(
		H3(Text("Night crossing")).Element().Style(DesignTypography("title"), M(0)),
		P(Text("The last boat leaves at 22:10 and lights the channel buoys on its way out.")).Element().Style(M(0)),
	).Element().Style(
		BgColor(TokenSurface), TextColor(TokenInk),
		Border(), BorderColor(TokenEdge), Rounded(Literal("var(--radius-lantern-corner)")),
		Shadow(Literal("var(--shadow-lantern-lift)")),
		CssP(6), CssFlex(), FlexCol(), Gap(2),
	))
}
