package heading

// recipe is the heading's default look: semibold, in the theme's
// foreground colour, tightening its letters as it grows.
var recipe = NewRecipe("heading",
	RecipeBase(
		RootStyle(M(0), TextColor(TokenInk), CssData(SelectorParam("truncate"), Truncate())),
	),

	RecipeVariant(KeySize, string(SizeXs), RootStyle(TextXs())),
	RecipeVariant(KeySize, string(SizeSm), RootStyle(TextSm())),
	RecipeVariant(KeySize, string(SizeMd), RootStyle(TextBase())),
	RecipeVariant(KeySize, string(SizeLg), RootStyle(TextLg())),
	RecipeVariant(KeySize, string(SizeXl), RootStyle(TextXl())),
	RecipeVariant(KeySize, string(Size2xl), RootStyle(Text2xl())),
	RecipeVariant(KeySize, string(Size3xl), RootStyle(Text3xl(), TrackingTight())),
	RecipeVariant(KeySize, string(Size4xl), RootStyle(Text4xl(), TrackingTight())),
	RecipeVariant(KeySize, string(Size5xl), RootStyle(Text5xl(), TrackingTight())),
	RecipeVariant(KeySize, string(Size6xl), RootStyle(Text6xl(), TrackingTighter())),
	RecipeVariant(KeySize, string(Size7xl), RootStyle(Text7xl(), TrackingTighter())),

	RecipeVariant(keyWeight, string(WeightNormal), RootStyle(FontNormal())),
	RecipeVariant(keyWeight, string(WeightMedium), RootStyle(FontMedium())),
	RecipeVariant(keyWeight, string(WeightSemibold), RootStyle(FontSemibold())),
	RecipeVariant(keyWeight, string(WeightBold), RootStyle(FontBold())),
	RecipeVariant(keyWeight, string(WeightExtrabold), RootStyle(FontExtraBold())),

	RecipeDefault(KeySize, string(SizeXl)),
	RecipeDefault(keyWeight, string(WeightSemibold)),
)
