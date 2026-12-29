package skipnav

// recipe is the skip link's look. Apps can extend it.
var recipe = NewRecipe("skip-nav",
	RecipeBase(
		RootStyle(
			SrOnly(), OverflowHidden(), // SrOnly writes no valid overflow value
			Focus(
				NotSrOnly(), Fixed(), CssTop(4), Start(4), Z(9999),
				Px(4), Py(2), RoundedMd(), ShadowLg(), FontMedium(), NoUnderline(),
				BgColor(TokenPaletteSolid), TextColor(TokenPaletteContrast),
				OutlineColor(TokenPaletteFocusRing),
			),
		),
		PartStyle(partContent, Focus(OutlineNone())),
	),
)
