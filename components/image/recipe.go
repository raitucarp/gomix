package image

// recipe is the image's default look. Apps can extend it.
var recipe = NewRecipe("image",
	RecipeBase(
		RootStyle(InlineBlock(), Relative(), MaxWFull(), AlignMiddle(), OverflowHidden()),
		PartStyle(partPicture, Block(), WFull(), HFull()),
		PartStyle(partFallback,
			Hidden(), Absolute(), Inset(0), ItemsCenter(), JustifyCenter(),
			BgColor(TokenSurfaceTint), TextColor(TokenInkFaint),
			In(SelectorParam(`[data-state="error"]`), Flex()),
		),
		PartStyle(partPicture,
			In(SelectorParam(`[data-state="error"]:has(> .gomix-image__fallback)`), Invisible()),
		),
	),

	RecipeVariant(keyFit, string(FitCover), PartStyle(partPicture, ObjectCover())),
	RecipeVariant(keyFit, string(FitContain), PartStyle(partPicture, ObjectContain())),
	RecipeVariant(keyFit, string(FitFill), PartStyle(partPicture, ObjectFill())),
	RecipeVariant(keyFit, string(FitNone), PartStyle(partPicture, ObjectNone())),
	RecipeVariant(keyFit, string(FitScaleDown), PartStyle(partPicture, ObjectScaleDown())),

	RecipeVariant(keyAspectRatio, string(AspectRatioSquare), RootStyle(Aspect(Ratio(Number(1), Number(1))))),
	RecipeVariant(keyAspectRatio, string(AspectRatioPortrait), RootStyle(Aspect(Ratio(Number(3), Number(4))))),
	RecipeVariant(keyAspectRatio, string(AspectRatioLandscape), RootStyle(Aspect(Ratio(Number(4), Number(3))))),
	RecipeVariant(keyAspectRatio, string(AspectRatioVideo), RootStyle(Aspect(Ratio(Number(16), Number(9))))),
	RecipeVariant(keyAspectRatio, string(AspectRatioWide), RootStyle(Aspect(Ratio(Number(21), Number(9))))),

	RecipeVariant(keyShape, string(ShapeSquare), RootStyle(RoundedNone())),
	RecipeVariant(keyShape, string(ShapeRounded), RootStyle(RoundedLg())),
	RecipeVariant(keyShape, string(ShapeCircle), RootStyle(Rounded(ValuePx(9999)))),

	RecipeDefault(keyFit, string(FitCover)),
	RecipeDefault(keyShape, string(ShapeSquare)),
)
