package grid

// recipe is the grid's default look. Apps can extend it.
var recipe = NewRecipe("grid",
	RecipeBase(
		RootStyle(Grid()),
		PartStyle(partItem, MinW(0)),
	),

	RecipeVariant(keyAutoFlow, string(AutoFlowRow), RootStyle(GridFlowRow())),
	RecipeVariant(keyAutoFlow, string(AutoFlowColumn), RootStyle(GridFlowCol())),
	RecipeVariant(keyAutoFlow, string(AutoFlowDense), RootStyle(GridFlowDense())),
	RecipeVariant(keyAutoFlow, string(AutoFlowRowDense), RootStyle(GridFlowRowDense())),
	RecipeVariant(keyAutoFlow, string(AutoFlowColumnDense), RootStyle(GridFlowColDense())),

	RecipeVariant(keyAlign, string(AlignStart), RootStyle(ItemsStart())),
	RecipeVariant(keyAlign, string(AlignCenter), RootStyle(ItemsCenter())),
	RecipeVariant(keyAlign, string(AlignEnd), RootStyle(ItemsEnd())),
	RecipeVariant(keyAlign, string(AlignStretch), RootStyle(ItemsStretch())),
	RecipeVariant(keyAlign, string(AlignBaseline), RootStyle(ItemsBaseline())),

	RecipeVariant(keyInline, "true", RootStyle(InlineGrid())),
)
