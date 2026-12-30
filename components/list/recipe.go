package list

// recipe is the list's default look: markers in the palette's text colour,
// and room between items.
var recipe = NewRecipe("list", recipeOptions()...)

// recipeOptions builds the recipe: the base styles, then one variant per
// marker style.
func recipeOptions() []RecipeOption {
	options := []RecipeOption{
		RecipeBase(
			RootStyle(M(0), Ps(6), In(SelectorParam("li"), Mt(2))),
			PartStyle(partItem,
				Marker(TextColor(TokenPaletteInk)),
				Not(SelectorParam(":first-child"), Mt(2)),
				Has(SelectorParam("> .gomix-list__indicator"), Flex(), ItemsStart(), Gap(2), ListNone()),
			),
			PartStyle(partIndicator,
				InlineFlex(), FlexNone(), ItemsCenter(), HValueBy(Literal("1lh")),
				TextColor(TokenPaletteInk),
			),
		),
		RecipeVariant(keyMarker, string(MarkerNone), RootStyle(ListNone(), Ps(0))),
	}
	for _, marker := range markerStyles {
		options = append(options, RecipeVariant(keyMarker, string(marker), RootStyle(List(Literal(string(marker))))))
	}
	return options
}
