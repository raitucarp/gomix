package portal

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
)

// recipe keeps a portal's root out of the layout. Apps can extend it.
var recipe = ui.NewRecipe("portal",
	ui.RecipeBase(ui.RootStyle(styles.Contents())),
)
