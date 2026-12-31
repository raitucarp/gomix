package native_checkbox

// recipe is the native checkbox's look: the platform's own control,
// tinted with the palette's fill when a palette is set. Apps can extend it.
var recipe = NewRecipe("native-checkbox",
	RecipeBase(
		RootStyle(Accent(TokenPaletteFill), CursorPointer(), Disabled(CursorNotAllowed())),
	),
)
