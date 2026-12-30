package center

// recipe is the center's default look. Apps can extend it.
//
// An absolute center centres with auto margins inside zero insets rather
// than a translation, so it stays centred in right-to-left text and leaves
// the translate property free for animations.
var recipe = NewRecipe("center",
	RecipeBase(RootStyle(Flex(), ItemsCenter(), JustifyCenter())),
	RecipeVariant(keyInline, "true", RootStyle(InlineFlex())),

	RecipeVariant(keyAbsolute, string(AbsoluteBoth), RootStyle(Absolute(), Inset(0), MAuto(), WFit(), HFit())),
	RecipeVariant(keyAbsolute, string(AbsoluteHorizontal), RootStyle(Absolute(), InsetX(0), MxAuto(), WFit())),
	RecipeVariant(keyAbsolute, string(AbsoluteVertical), RootStyle(Absolute(), InsetY(0), MyAuto(), HFit())),
)
