package meter

// recipe is the meter's default look. Apps can extend it.
var recipe = NewRecipe("meter",
	RecipeBase(
		RootStyle(Flex(), FlexWrap(), ItemsCenter(), JustifyBetween(), GapX(2), GapY(1), WFull()),
		PartStyle(partLabel, FontMedium(), TextColor(TokenFg)),
		PartStyle(partValueText, TextColor(TokenFgMuted), TabularNums()),
		PartStyle(partTrack,
			Block(), WFull(), AppearanceNone(), BorderNone(), OverflowHidden(), Rounded(Literal("9999px")),
			BgColor(TokenBgMuted),
			CSSProperty(tokenOptimum.Property(), TokenPaletteSolid.Var()),
			CSSProperty(tokenSuboptimum.Property(), TokenFgWarning.Var()),
			CSSProperty(tokenCritical.Property(), TokenFgError.Var()),
		),
	),

	RecipeVariant(KeyVariant, string(Outline)),
	RecipeVariant(KeyVariant, string(Subtle), PartStyle(partTrack, BgColor(TokenPaletteMuted))),

	RecipeVariant(KeySize, string(SizeXs), RootStyle(TextXs()), PartStyle(partTrack, HValueBy(Rem(0.375)))),
	RecipeVariant(KeySize, string(SizeSm), RootStyle(TextXs()), PartStyle(partTrack, H(2))),
	RecipeVariant(KeySize, string(SizeMd), RootStyle(TextSm()), PartStyle(partTrack, HValueBy(Rem(0.625)))),
	RecipeVariant(KeySize, string(SizeLg), RootStyle(TextSm()), PartStyle(partTrack, H(3))),
	RecipeVariant(KeySize, string(SizeXl), RootStyle(TextBase()), PartStyle(partTrack, H(4))),

	RecipeDefault(KeyVariant, string(Outline)),
	RecipeDefault(KeySize, string(SizeMd)),

	RecipeStylesheet(stylesheet),
)
