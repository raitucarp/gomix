package virtual_list

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// The parts of a virtual list, each a class and data-part on its element.
const (
	partViewport = "viewport"
	partList     = "list"
	partRow      = "row"
	partMore     = "more"
	partStatus   = "status"
)

// recipe is a virtual list's default look: a bordered window that
// scrolls, rows that keep their height and are divided by lines, and the
// link to the next page under it. Apps can extend it.
var recipe = ui.NewRecipe("virtual-list",
	ui.RecipeBase(
		ui.RootStyle(styles.Grid(), styles.Gap(2), styles.MinW(0)),
		ui.PartStyle(partViewport,
			styles.MaxH(96), styles.OverflowYAuto(), styles.RoundedMd(), styles.Border(), styles.BorderColor(ui.TokenEdge), styles.BgColor(ui.TokenSurface),
			styles.FocusVisible(styles.OutlineSolid(), ui.OutlineWidth(2), styles.OutlineColor(ui.TokenPaletteHalo), styles.OutlineOffset(value.Px(2))),
		),
		ui.PartStyle(partList, styles.M(0), styles.P(0), styles.ListNone()),
		ui.PartStyle(partRow,
			styles.Flex(), styles.ItemsCenter(), styles.Gap(3), styles.Px(4), styles.OverflowHidden(),
			styles.BorderB(), styles.BorderColor(ui.TokenEdge), styles.TextSm(), styles.TextColor(ui.TokenInk),
		),
		ui.PartStyle(partMore, styles.JustifySelfCenter(), styles.TextSm(), styles.TextColor(ui.TokenPaletteInk)),
		ui.PartStyle(partStatus, styles.SrOnly()),
	),
)
