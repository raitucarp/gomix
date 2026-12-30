package text

// recipe is the text's default look. A text sets no size, weight or colour
// of its own until an option chooses one, so it fits the text around it.
var recipe = NewRecipe("text",
	RecipeBase(
		RootStyle(M(0), CssData(SelectorParam("truncate"), Truncate())),
	),

	RecipeVariant(KeySize, string(SizeXs), RootStyle(TextXs())),
	RecipeVariant(KeySize, string(SizeSm), RootStyle(TextSm())),
	RecipeVariant(KeySize, string(SizeMd), RootStyle(TextBase())),
	RecipeVariant(KeySize, string(SizeLg), RootStyle(TextLg())),
	RecipeVariant(KeySize, string(SizeXl), RootStyle(TextXl())),
	RecipeVariant(KeySize, string(Size2xl), RootStyle(Text2xl())),

	RecipeVariant(keyWeight, string(WeightLight), RootStyle(FontLight())),
	RecipeVariant(keyWeight, string(WeightNormal), RootStyle(FontNormal())),
	RecipeVariant(keyWeight, string(WeightMedium), RootStyle(FontMedium())),
	RecipeVariant(keyWeight, string(WeightSemibold), RootStyle(FontSemibold())),
	RecipeVariant(keyWeight, string(WeightBold), RootStyle(FontBold())),

	RecipeVariant(keyTone, string(ToneMuted), RootStyle(TextColor(TokenInkSoft))),
	RecipeVariant(keyTone, string(ToneSubtle), RootStyle(TextColor(TokenInkFaint))),
	RecipeVariant(keyTone, string(ToneError), RootStyle(TextColor(TokenInkError))),
	RecipeVariant(keyTone, string(ToneWarning), RootStyle(TextColor(TokenInkWarning))),
	RecipeVariant(keyTone, string(ToneSuccess), RootStyle(TextColor(TokenInkSuccess))),
	RecipeVariant(keyTone, string(ToneInfo), RootStyle(TextColor(TokenInkInfo))),
)
