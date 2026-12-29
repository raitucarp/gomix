package scroll_area

// recipe is the scroll area's default look. Apps can extend it.
var recipe = NewRecipe("scroll-area",
	RecipeBase(
		RootStyle(
			Relative(), ScrollbarGutterStable(), RoundedMd(),
			ScrollbarThumbColor(TokenBorderEmphasized),
			FocusVisible(OutlineColor(TokenPaletteFocusRing)),
		),
	),

	RecipeVariant(KeyVariant, string(OnHover),
		RootStyle(
			ScrollbarColorTransparent(),
			Hover(ScrollbarThumbColor(TokenBorderEmphasized)),
			FocusVisible(ScrollbarThumbColor(TokenBorderEmphasized)),
		),
	),
	RecipeVariant(KeyVariant, string(Always)),

	RecipeVariant(KeySize, string(SizeSm), RootStyle(ScrollbarThin())),
	RecipeVariant(KeySize, string(SizeMd), RootStyle(ScrollbarAuto())),

	RecipeVariant(keyAxis, string(AxisVertical), RootStyle(OverflowYAuto(), OverflowXHidden())),
	RecipeVariant(keyAxis, string(AxisHorizontal),
		RootStyle(OverflowXAuto(), OverflowYHidden()),
		PartStyle(partContent, WMax(), MinWFull()),
	),
	RecipeVariant(keyAxis, string(AxisBoth),
		RootStyle(OverflowAuto()),
		PartStyle(partContent, WMax(), MinWFull()),
	),

	RecipeDefault(KeyVariant, string(OnHover)),
	RecipeDefault(KeySize, string(SizeSm)),
	RecipeDefault(keyAxis, string(AxisVertical)),
)
