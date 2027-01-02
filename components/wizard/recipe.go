package wizard

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
)

// The parts of a wizard, each a class and data-part on its element.
const (
	partCount   = "count"
	partReview  = "review"
	partSection = "section"
	partDefault = "default"
)

// recipe is a wizard's default look: the progress, then the step, then
// its buttons, with room between them. The default button that Enter
// presses is there for keyboards alone. Apps can extend it.
var recipe = ui.NewRecipe("wizard",
	ui.RecipeBase(
		ui.RootStyle(styles.Grid(), styles.Gap(8), styles.MinW(0)),
		ui.PartStyle(partCount, styles.Block(), styles.TextSm(), styles.FontNormal(), styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partReview, styles.Grid(), styles.Gap(8)),
		ui.PartStyle(partSection, styles.Grid(), styles.Gap(3), styles.JustifyItemsStart()),
		ui.PartStyle(partDefault, styles.SrOnly()),
	),
)
