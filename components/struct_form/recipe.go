package struct_form

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
)

// The parts of a struct form, each a class and data-part on its element.
const (
	partFields  = "fields"
	partActions = "actions"
	partSummary = "summary"
	partEntry   = "entry"
	partTerm    = "term"
	partDetail  = "detail"
)

// recipe is a struct form's default look: the fields stacked like a
// form's, the buttons in a row after them, and a summary of answers as
// label and value pairs. Apps can extend it.
var recipe = ui.NewRecipe("struct-form",
	ui.RecipeBase(
		ui.PartStyle(partFields, styles.Grid(), styles.Gap(6), styles.MinW(0)),
		ui.PartStyle(partActions, styles.Flex(), styles.FlexWrap(), styles.ItemsCenter(), styles.Gap(3)),
		ui.PartStyle(partSummary, styles.Grid(), styles.Gap(3), styles.M(0)),
		ui.PartStyle(partEntry, styles.Grid(), styles.Gap(1)),
		ui.PartStyle(partTerm, styles.TextSm(), styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partDetail, styles.M(0), styles.TextColor(ui.TokenInk), styles.FontMedium()),
	),
)
