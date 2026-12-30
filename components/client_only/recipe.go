package clientonly

// recipe keeps the wrappers out of the layout and shows the fallback
// only while the content right before it is still cloaked, that is until
// Alpine starts. Apps can extend it.
var recipe = NewRecipe("client-only",
	RecipeBase(
		RootStyle(Contents()),
		PartStyle(partContent, Contents(), Is(SelectorParam("[x-cloak]"), Hidden())),
		PartStyle(partFallback, Hidden(), Is(SelectorParam("[x-cloak] + *"), Contents())),
	),
)
