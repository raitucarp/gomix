package code

// preformatted undoes the chip inside a pre element, where the code is a
// block that its container draws. Each variant applies it, so it wins over
// the variant's own colours.
var preformatted = In(SelectorParam("pre"),
	BgTransparent(), TextInherit(), Border(Literal("0")), CssP(0), RoundedNone(),
	TextSizeBy(Literal("inherit")), LeadingBy(Literal("inherit")),
)

// recipe is the code chip's default look. Sizes come before variants so
// that preformatted, applied by each variant, also undoes their padding.
var recipe = NewRecipe("code",
	RecipeBase(
		RootStyle(FontMono(), RoundedSm(), BoxDecorationClone(), WrapBreakWord()),
	),

	RecipeVariant(KeySize, string(SizeXs), RootStyle(TextXs(), Px(1))),
	RecipeVariant(KeySize, string(SizeSm), RootStyle(TextSm(), Px(1), PyBy(Literal("0.0625rem")))),
	RecipeVariant(KeySize, string(SizeMd), RootStyle(TextBase(), Px(2), PyBy(Literal("0.125rem")))),
	RecipeVariant(KeySize, string(SizeLg), RootStyle(TextLg(), Px(2), PyBy(Literal("0.125rem")))),

	RecipeVariant(KeyVariant, string(Solid),
		RootStyle(BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill), preformatted),
	),
	RecipeVariant(KeyVariant, string(Subtle),
		RootStyle(BgColor(TokenPaletteSurfaceSoft), TextColor(TokenPaletteInk), preformatted),
	),
	RecipeVariant(KeyVariant, string(Outline),
		RootStyle(Border(), BorderColor(TokenPaletteEdge), TextColor(TokenPaletteInk), preformatted),
	),
	RecipeVariant(KeyVariant, string(Surface),
		RootStyle(BgColor(TokenPaletteSurfaceSoft), Border(), BorderColor(TokenPaletteSurfaceTint), TextColor(TokenPaletteInk), preformatted),
	),
	RecipeVariant(KeyVariant, string(Plain),
		RootStyle(TextColor(TokenPaletteInk), preformatted),
	),

	RecipeDefault(KeyVariant, string(Subtle)),
	RecipeDefault(KeySize, string(SizeSm)),
)
