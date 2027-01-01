package themescope

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
)

// keyTransparent is the variant key Transparent sets.
const keyTransparent ui.VariantKey = "transparent"

// recipe paints a scope with its own background and text colour, which
// is what makes a forced scheme visible. Apps can extend it.
var recipe = ui.NewRecipe("theme-scope",
	ui.RecipeBase(ui.RootStyle(styles.BgColor(ui.TokenSurface), styles.TextColor(ui.TokenInk))),
	ui.RecipeVariant(keyTransparent, "true", ui.RootStyle(styles.BgTransparent())),
)
