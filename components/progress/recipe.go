package progress

// recipe is the progress bar's default look. Apps can extend it.
var recipe = NewRecipe("progress",
	RecipeBase(
		RootStyle(Flex(), FlexWrap(), ItemsCenter(), JustifyBetween(), GapX(2), GapY(1), WFull()),
		PartStyle(partLabel, FontMedium(), TextColor(TokenInk)),
		PartStyle(partValueText, TextColor(TokenInkSoft), TabularNums()),
		PartStyle(partTrack,
			Block(), WFull(), AppearanceNone(), BorderNone(), OverflowHidden(),
			BgColor(TokenSurfaceTint), TextColor(TokenPaletteFill),
			CSSProperty(tokenRange.Property(), TokenPaletteFill.Var()),
		),
	),

	RecipeVariant(KeyVariant, string(Outline)),
	RecipeVariant(KeyVariant, string(Subtle), PartStyle(partTrack, BgColor(TokenPaletteSurfaceTint))),

	RecipeVariant(keyShape, string(ShapeRounded), PartStyle(partTrack, RoundedSm())),
	RecipeVariant(keyShape, string(ShapeSquare), PartStyle(partTrack, RoundedNone())),
	RecipeVariant(keyShape, string(ShapeFull), PartStyle(partTrack, Rounded(Literal("9999px")))),

	RecipeVariant(keyStriped, "true"),
	RecipeVariant(keyAnimated, "true"),

	RecipeVariant(KeySize, string(SizeXs), RootStyle(TextXs()), PartStyle(partTrack, HValueBy(Rem(0.375)))),
	RecipeVariant(KeySize, string(SizeSm), RootStyle(TextXs()), PartStyle(partTrack, H(2))),
	RecipeVariant(KeySize, string(SizeMd), RootStyle(TextSm()), PartStyle(partTrack, HValueBy(Rem(0.625)))),
	RecipeVariant(KeySize, string(SizeLg), RootStyle(TextSm()), PartStyle(partTrack, H(3))),
	RecipeVariant(KeySize, string(SizeXl), RootStyle(TextBase()), PartStyle(partTrack, H(4))),

	RecipeDefault(KeyVariant, string(Outline)),
	RecipeDefault(keyShape, string(ShapeRounded)),
	RecipeDefault(KeySize, string(SizeMd)),

	RecipeStylesheet(stylesheet),
)
