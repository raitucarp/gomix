package native_radio

// recipe is the native radio button's look: the platform's own control,
// tinted with the palette's fill when a palette is set. Apps can extend it.
var recipe = NewRecipe("native-radio",
	RecipeBase(
		RootStyle(Accent(TokenPaletteFill), CursorPointer(), Disabled(CursorNotAllowed())),
	),
)
