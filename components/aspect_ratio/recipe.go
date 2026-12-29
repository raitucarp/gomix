package aspect_ratio

// recipe is the aspect ratio's default look. Apps can extend it.
var recipe = NewRecipe("aspect-ratio",
	RecipeBase(RootStyle(
		Relative(), Aspect(Fraction(Number(4), Number(3))),
		DirectChildren(
			Absolute(), Inset(0), WFull(), HFull(),
			Flex(), ItemsCenter(), JustifyCenter(), OverflowHidden(), ObjectCover(),
		),
	)),
)
