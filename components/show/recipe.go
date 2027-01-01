package show

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
)

// recipe lays out a show bound to Alpine state: its wrappers add no box,
// and the fallback hides while its own root is open. A toggle is a
// checkbox beside its label. Apps can extend it.
var recipe = ui.NewRecipe("show",
	ui.RecipeBase(
		ui.RootStyle(styles.Contents()),
		ui.PartStyle(partContent, styles.Contents()),
		ui.PartStyle(partFallback, styles.Contents(), styles.Is(styles.SelectorParam(`[data-state="`+stateOpen+`"] > *`), styles.Hidden())),
		ui.PartStyle(partScope, styles.Grid(), styles.Gap(3)),
		ui.PartStyle(partToggle, styles.InlineFlex(), styles.ItemsCenter(), styles.Gap(2), styles.CursorPointer(), styles.SelectNone(), styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partToggleInput, styles.W(4), styles.H(4), styles.M(0), styles.CursorPointer()),
	),
)
