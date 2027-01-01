package native_checkbox

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
)

// recipe is the native checkbox's look: the platform's own control,
// tinted with the palette's fill when a palette is set. Apps can extend it.
var recipe = ui.NewRecipe("native-checkbox",
	ui.RecipeBase(
		ui.RootStyle(styles.Accent(ui.TokenPaletteFill), styles.CursorPointer(), styles.Disabled(styles.CursorNotAllowed())),
	),
)
