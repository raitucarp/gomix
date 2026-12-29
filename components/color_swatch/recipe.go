package color_swatch

// recipe is the colour swatch's default look. The element's text colour is
// the swatch colour, which a pseudo-element paints over the checkerboard.
var recipe = NewRecipe("color-swatch",
	RecipeBase(
		RootStyle(
			Relative(), InlineBlock(), FlexNone(), OverflowHidden(), AlignMiddle(),
			Bg(checkerboard), BgSize(checkerboardTile),
			After(
				Content(Literal(`""`)), Absolute(), Inset(0), BgCurrent(),
				Shadow(hairline),
			),
		),
	),

	RecipeVariant(KeySize, string(Size2xs), RootStyle(W(3), H(3))),
	RecipeVariant(KeySize, string(SizeXs), RootStyle(W(4), H(4))),
	RecipeVariant(KeySize, string(SizeSm), RootStyle(W(5), H(5))),
	RecipeVariant(KeySize, string(SizeMd), RootStyle(W(6), H(6))),
	RecipeVariant(KeySize, string(SizeLg), RootStyle(W(8), H(8))),
	RecipeVariant(KeySize, string(SizeXl), RootStyle(W(10), H(10))),
	RecipeVariant(KeySize, string(Size2xl), RootStyle(W(12), H(12))),

	RecipeVariant(keyShape, string(Square), RootStyle(RoundedNone(), After(RoundedNone()))),
	RecipeVariant(keyShape, string(Rounded), RootStyle(RoundedSm(), After(RoundedSm()))),
	RecipeVariant(keyShape, string(Circle), RootStyle(RoundedFull(), After(RoundedFull()))),

	RecipeDefault(KeySize, string(SizeMd)),
	RecipeDefault(keyShape, string(Rounded)),
)
