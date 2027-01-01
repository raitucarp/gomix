package visuallyhidden

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
)

// keyFocusable is the variant key a focusable element sets.
const keyFocusable ui.VariantKey = "focusable"

// recipe is the visually hidden look. Apps can extend it. SrOnly is
// followed by OverflowHidden because SrOnly writes no valid overflow
// value.
var recipe = ui.NewRecipe("visually-hidden",
	ui.RecipeBase(ui.RootStyle(styles.SrOnly(), styles.OverflowHidden())),
	ui.RecipeVariant(keyFocusable, "true",
		ui.RootStyle(styles.Focus(styles.NotSrOnly()), styles.FocusWithin(styles.NotSrOnly())),
	),
)
