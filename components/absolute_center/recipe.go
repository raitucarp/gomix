package absolute_center

// recipe is the absolute center's default look. Apps can extend it.
//
// It centres with auto margins inside zero insets rather than a
// translation, so it stays centred in right-to-left text and leaves the
// translate property free for animations.
var recipe = NewRecipe("absolute-center",
	RecipeBase(RootStyle(Absolute(), Flex(), ItemsCenter(), JustifyCenter())),

	RecipeVariant(keyAxis, string(AxisBoth), RootStyle(Inset(0), MAuto(), WFit(), HFit())),
	RecipeVariant(keyAxis, string(AxisHorizontal), RootStyle(InsetX(0), MxAuto(), WFit())),
	RecipeVariant(keyAxis, string(AxisVertical), RootStyle(InsetY(0), MyAuto(), HFit())),

	RecipeDefault(keyAxis, string(AxisBoth)),
)
