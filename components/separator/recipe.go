package separator

// recipe is the separator's default look. Apps can extend it.
var recipe = NewRecipe("separator",
	RecipeBase(
		RootStyle(M(0), Border(Number(0)), BorderColor(TokenBorder), FlexNone()),
		PartStyle(partLine, Grow(), Border(Number(0)), BorderColor(TokenBorder)),
		PartStyle(partLabel, FlexNone(), TextSm(), TextColor(TokenFgMuted)),
	),

	RecipeVariant(KeyVariant, string(Solid), RootStyle(BorderSolid()), PartStyle(partLine, BorderSolid())),
	RecipeVariant(KeyVariant, string(Dashed), RootStyle(BorderDashed()), PartStyle(partLine, BorderDashed())),
	RecipeVariant(KeyVariant, string(Dotted), RootStyle(BorderDotted()), PartStyle(partLine, BorderDotted())),

	RecipeVariant(KeySize, string(SizeXs), RootStyle(thicknessOf(0.5))),
	RecipeVariant(KeySize, string(SizeSm), RootStyle(thicknessOf(1))),
	RecipeVariant(KeySize, string(SizeMd), RootStyle(thicknessOf(2))),
	RecipeVariant(KeySize, string(SizeLg), RootStyle(thicknessOf(3))),

	RecipeVariant(KeyOrientation, string(OrientationHorizontal),
		RootStyle(BorderT(thickness)),
		PartStyle(partLine, BorderT(thickness)),
	),
	RecipeVariant(KeyOrientation, string(OrientationVertical),
		RootStyle(BorderS(thickness), SelfStretch(), HAuto()),
		PartStyle(partLine, BorderS(thickness)),
	),

	RecipeVariant(keyLabelled, "true",
		RootStyle(Flex(), ItemsCenter(), Gap(3), Border(Number(0))),
	),
	RecipeCompound(map[VariantKey]string{keyLabelled: "true", KeyOrientation: string(OrientationVertical)},
		RootStyle(FlexCol()),
	),

	RecipeDefault(KeyVariant, string(Solid)),
	RecipeDefault(KeySize, string(SizeSm)),
	RecipeDefault(KeyOrientation, string(OrientationHorizontal)),
)

// thicknessOf sets the line thickness to pixels.
func thicknessOf(pixels float64) ApplyProp {
	return CSSProperty(thickness.Property(), ValuePx(pixels).Value())
}
