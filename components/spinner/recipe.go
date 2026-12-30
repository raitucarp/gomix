package spinner

// recipe is the spinner's default look. Apps can extend it.
var recipe = NewRecipe("spinner",
	RecipeBase(
		RootStyle(
			InlineBlock(), FlexNone(), Rounded(Literal("9999px")), AnimateSpin(),
			// Per-axis colours rather than the border-color shorthand, which
			// would be written after, and override, the transparent sides.
			Border(Rem(0.125)), BorderSolid(), BorderXCurrent(), BorderYCurrent(),
			BorderBottomTransparent(), BorderStartTransparent(),
			CssData(SelectorParam("palette"), TextColor(TokenPaletteInk)),
		),
	),

	RecipeVariant(KeySize, string(SizeInherit), RootStyle(SizeBy(ValueEm(1)))),
	RecipeVariant(KeySize, string(SizeXs), RootStyle(W(3), H(3))),
	RecipeVariant(KeySize, string(SizeSm), RootStyle(W(4), H(4))),
	RecipeVariant(KeySize, string(SizeMd), RootStyle(W(5), H(5))),
	RecipeVariant(KeySize, string(SizeLg), RootStyle(W(8), H(8), Border(Rem(0.1875)))),
	RecipeVariant(KeySize, string(SizeXl), RootStyle(W(10), H(10), Border(Rem(0.1875)))),

	RecipeDefault(KeySize, string(SizeMd)),
)
