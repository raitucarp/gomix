package icon

// recipe is the icon's default look. Apps can extend it.
var recipe = NewRecipe("icon",
	RecipeBase(
		RootStyle(
			InlineBlock(), FlexNone(), AlignMiddle(),
			CssData(SelectorParam("spin"), MotionSafe(AnimateSpin())),
		),
	),

	RecipeVariant(KeySize, string(SizeInherit), RootStyle(SizeBy(ValueEm(1)))),
	RecipeVariant(KeySize, string(SizeXs), RootStyle(SizeBy(Rem(0.75)))),
	RecipeVariant(KeySize, string(SizeSm), RootStyle(SizeBy(Rem(1)))),
	RecipeVariant(KeySize, string(SizeMd), RootStyle(SizeBy(Rem(1.25)))),
	RecipeVariant(KeySize, string(SizeLg), RootStyle(SizeBy(Rem(1.5)))),
	RecipeVariant(KeySize, string(SizeXl), RootStyle(SizeBy(Rem(1.75)))),
	RecipeVariant(KeySize, string(Size2xl), RootStyle(SizeBy(Rem(2)))),

	RecipeVariant(keyColor, string(ColorInherit), RootStyle(TextColor(Literal("inherit")))),
	RecipeVariant(keyColor, string(ColorMuted), RootStyle(TextColor(TokenInkSoft))),
	RecipeVariant(keyColor, string(ColorSubtle), RootStyle(TextColor(TokenInkFaint))),
	RecipeVariant(keyColor, string(ColorPalette), RootStyle(TextColor(TokenPaletteInk))),
	RecipeVariant(keyColor, string(ColorError), RootStyle(TextColor(TokenInkError))),
	RecipeVariant(keyColor, string(ColorWarning), RootStyle(TextColor(TokenInkWarning))),
	RecipeVariant(keyColor, string(ColorSuccess), RootStyle(TextColor(TokenInkSuccess))),
	RecipeVariant(keyColor, string(ColorInfo), RootStyle(TextColor(TokenInkInfo))),

	RecipeVariant(keyRotate, string(Rotate90), RootStyle(Rotate(90))),
	RecipeVariant(keyRotate, string(Rotate180), RootStyle(Rotate(180))),
	RecipeVariant(keyRotate, string(Rotate270), RootStyle(Rotate(270))),

	RecipeVariant(keyFlip, string(FlipHorizontal), RootStyle(Scale(Literal("-1 1")))),
	RecipeVariant(keyFlip, string(FlipVertical), RootStyle(Scale(Literal("1 -1")))),
	RecipeVariant(keyFlip, string(FlipBoth), RootStyle(Scale(Literal("-1 -1")))),

	RecipeDefault(KeySize, string(SizeInherit)),
	RecipeDefault(keyColor, string(ColorInherit)),
)
