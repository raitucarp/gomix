package container

// recipe is the container's default look. Apps can extend it.
var recipe = NewRecipe("container",
	RecipeBase(RootStyle(WFull(), MxAuto(), Px(4), Md(Px(6)), Lg(Px(8)))),

	RecipeVariant(KeySize, string(SizeSm), RootStyle(MaxW3xl())),
	RecipeVariant(KeySize, string(SizeMd), RootStyle(MaxW5xl())),
	RecipeVariant(KeySize, string(SizeLg), RootStyle(MaxW7xl())),
	RecipeVariant(KeySize, string(SizeXl), RootStyle(MaxWBy(Rem(90)))),

	RecipeVariant(keyFluid, "true", RootStyle(MaxWNone())),
	RecipeVariant(keyCenterContent, "true", RootStyle(Flex(), FlexCol(), ItemsCenter())),

	RecipeDefault(KeySize, string(SizeXl)),
)
