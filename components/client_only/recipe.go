package clientonly

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
)

// recipe keeps the wrappers out of the layout and shows the fallback
// only while the content right before it is still cloaked, that is until
// Alpine starts. Apps can extend it.
var recipe = ui.NewRecipe("client-only",
	ui.RecipeBase(
		ui.RootStyle(styles.Contents()),
		ui.PartStyle(partContent, styles.Contents(), styles.Is(styles.SelectorParam("[x-cloak]"), styles.Hidden())),
		ui.PartStyle(partFallback, styles.Hidden(), styles.Is(styles.SelectorParam("[x-cloak] + *"), styles.Contents())),
	),
)
