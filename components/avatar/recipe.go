package avatar

// recipe is the avatar's default look. Apps can extend it.
var recipe = NewRecipe("avatar",
	RecipeBase(
		RootStyle(
			InlineFlex(), ItemsCenter(), JustifyCenter(), Relative(), FlexNone(),
			AlignMiddle(), FontMedium(), SelectNone(), Uppercase(),
		),
		PartStyle(partFallback,
			Flex(), ItemsCenter(), JustifyCenter(), WFull(), HFull(),
			Rounded(Literal("inherit")), LeadingNone(),
			DirectChildren(SizeBy(Percent(60))),
		),
		PartStyle(partImage,
			Absolute(), Inset(0), WFull(), HFull(), ObjectCover(), Rounded(Literal("inherit")),
			In(SelectorParam(`.gomix-avatar[data-state="error"]`), Hidden()),
		),
		PartStyle(partStatus,
			Absolute(), End(0), CssBottom(0), SizeBy(Percent(30)), Rounded(ValuePx(9999)),
			Border(Rem(0.125)), BorderColor(TokenSurface), BgColor(TokenInkFaint),
			CssData(SelectorParam(`status="online"`), BgColor(TokenInkSuccess)),
			CssData(SelectorParam(`status="away"`), BgColor(TokenInkWarning)),
			CssData(SelectorParam(`status="busy"`), BgColor(TokenInkError)),
		),
	),

	RecipeVariant(KeyVariant, string(Solid),
		PartStyle(partFallback, BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill)),
	),
	RecipeVariant(KeyVariant, string(Subtle),
		PartStyle(partFallback, BgColor(TokenPaletteSurfaceTint), TextColor(TokenPaletteInk)),
	),
	RecipeVariant(KeyVariant, string(Outline),
		PartStyle(partFallback, Border(), BorderColor(TokenPaletteEdge), TextColor(TokenPaletteInk)),
	),

	RecipeVariant(KeySize, string(Size2xs), RootStyle(SizeBy(Rem(1.5)), TextXs())),
	RecipeVariant(KeySize, string(SizeXs), RootStyle(SizeBy(Rem(2)), TextXs())),
	RecipeVariant(KeySize, string(SizeSm), RootStyle(SizeBy(Rem(2.25)), TextSm())),
	RecipeVariant(KeySize, string(SizeMd), RootStyle(SizeBy(Rem(2.5)), TextSm())),
	RecipeVariant(KeySize, string(SizeLg), RootStyle(SizeBy(Rem(2.75)), TextBase())),
	RecipeVariant(KeySize, string(SizeXl), RootStyle(SizeBy(Rem(3)), TextLg())),
	RecipeVariant(KeySize, string(Size2xl), RootStyle(SizeBy(Rem(4)), TextXl())),
	RecipeVariant(KeySize, string(SizeFull), RootStyle(WFull(), HAuto(), Aspect(Ratio(Number(1), Number(1))))),

	RecipeVariant(keyShape, string(ShapeFull), RootStyle(Rounded(ValuePx(9999)))),
	RecipeVariant(keyShape, string(ShapeRounded), RootStyle(RoundedLg())),
	RecipeVariant(keyShape, string(ShapeSquare), RootStyle(RoundedNone())),

	RecipeDefault(KeyVariant, string(Subtle)),
	RecipeDefault(KeySize, string(SizeMd)),
	RecipeDefault(keyShape, string(ShapeFull)),
)
