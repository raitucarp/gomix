package visuallyhidden

// keyFocusable is the variant key a focusable element sets.
const keyFocusable VariantKey = "focusable"

// recipe is the visually hidden look. Apps can extend it. SrOnly is
// followed by OverflowHidden because SrOnly writes no valid overflow
// value.
var recipe = NewRecipe("visually-hidden",
	RecipeBase(RootStyle(SrOnly(), OverflowHidden())),
	RecipeVariant(keyFocusable, "true",
		RootStyle(Focus(NotSrOnly()), FocusWithin(NotSrOnly())),
	),
)
