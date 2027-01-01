package form

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
)

// recipe stacks a form's fields with room between them. Apps can extend it.
var recipe = ui.NewRecipe("form",
	ui.RecipeBase(
		ui.RootStyle(styles.Grid(), styles.Gap(6), styles.MinW(0)),
	),
)
