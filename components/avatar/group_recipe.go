package avatar

// groupRecipe is the avatar group's default look. Apps can extend it.
var groupRecipe = NewRecipe("avatar-group",
	RecipeBase(
		RootStyle(
			InlineFlex(), ItemsCenter(), Isolate(),
			DirectChildren(Border(Rem(0.125)), BorderColor(TokenSurface)),
		),
	),
	RecipeVariant(KeySize, string(Size2xs), RootStyle(Ps(1), DirectChildren(NegMs(1)))),
	RecipeVariant(KeySize, string(SizeXs), RootStyle(PsBy(Rem(0.375)), DirectChildren(MsBy(Rem(-0.375))))),
	RecipeVariant(KeySize, string(SizeSm), RootStyle(Ps(2), DirectChildren(NegMs(2)))),
	RecipeVariant(KeySize, string(SizeMd), RootStyle(PsBy(Rem(0.625)), DirectChildren(MsBy(Rem(-0.625))))),
	RecipeVariant(KeySize, string(SizeLg), RootStyle(Ps(3), DirectChildren(NegMs(3)))),
	RecipeVariant(KeySize, string(SizeXl), RootStyle(PsBy(Rem(0.875)), DirectChildren(MsBy(Rem(-0.875))))),
	RecipeVariant(KeySize, string(Size2xl), RootStyle(Ps(4), DirectChildren(NegMs(4)))),
	RecipeDefault(KeySize, string(SizeMd)),
)
