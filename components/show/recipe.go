package show

// recipe lays out a show bound to Alpine state: its wrappers add no box,
// and the fallback hides while its own root is open. A toggle is a
// checkbox beside its label. Apps can extend it.
var recipe = NewRecipe("show",
	RecipeBase(
		RootStyle(Contents()),
		PartStyle(partContent, Contents()),
		PartStyle(partFallback, Contents(), Is(SelectorParam(`[data-state="`+stateOpen+`"] > *`), Hidden())),
		PartStyle(partScope, Grid(), Gap(3)),
		PartStyle(partToggle, InlineFlex(), ItemsCenter(), Gap(2), CursorPointer(), SelectNone(), TextColor(TokenInk)),
		PartStyle(partToggleInput, W(4), H(4), M(0), CursorPointer()),
	),
)
