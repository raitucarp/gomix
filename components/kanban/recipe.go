package kanban

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// The parts of a board, each a class and data-part on its element.
const (
	partInstructions = "instructions"
	partStatus       = "status"
	partColumns      = "columns"
	partColumn       = "column"
	partColumnTitle  = "column-title"
	partList         = "list"
	partCard         = "card"
	partCardTitle    = "card-title"
	partMoveForm     = "move-form"
	partSave         = "save"
)

// recipe is a board's default look: columns side by side that scroll
// along the inline axis, cards as raised tiles, and a picked-up card
// outlined. Apps can extend it.
var recipe = ui.NewRecipe("kanban",
	ui.RecipeBase(
		ui.RootStyle(styles.Grid(), styles.Gap(3), styles.MinW(0)),
		ui.PartStyle(partInstructions, styles.SrOnly()),
		ui.PartStyle(partStatus, styles.SrOnly()),
		ui.PartStyle(partColumns, styles.Flex(), styles.ItemsStart(), styles.Gap(4), styles.OverflowXAuto(), styles.Pb(2)),
		ui.PartStyle(partColumn,
			styles.Flex(), styles.FlexCol(), styles.Gap(3), styles.FlexNone(), styles.W(72), styles.P(3),
			styles.RoundedLg(), styles.Border(), styles.BorderColor(ui.TokenEdge), styles.BgColor(ui.TokenSurfaceSoft),
		),
		ui.PartStyle(partColumnTitle, styles.M(0), styles.TextSm(), styles.FontSemibold(), styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partList, styles.Flex(), styles.FlexCol(), styles.Gap(2), styles.M(0), styles.P(0), styles.ListNone(), styles.MinH(16)),
		ui.PartStyle(partCard,
			styles.Grid(), styles.Gap(1), styles.P(3), styles.RoundedMd(), styles.Border(), styles.BorderColor(ui.TokenEdge),
			styles.BgColor(ui.TokenSurface), styles.TextColor(ui.TokenInk), styles.TextSm(), styles.ShadowSm(), styles.CursorGrab(),
			styles.FocusVisible(styles.OutlineSolid(), ui.OutlineWidth(2), styles.OutlineColor(ui.TokenPaletteHalo), styles.OutlineOffset(value.Px(2))),
			styles.Data(styles.SelectorParam("grabbed"), styles.OutlineSolid(), ui.OutlineWidth(2), styles.OutlineColor(ui.TokenPaletteFill), styles.CursorGrabbing()),
			styles.Data(styles.SelectorParam("dragging"), styles.Opacity(value.Number(0.6)), styles.CursorGrabbing()),
		),
		ui.PartStyle(partCardTitle, styles.FontMedium()),
		ui.PartStyle(partMoveForm, styles.Flex(), styles.FlexWrap(), styles.ItemsCenter(), styles.Gap(2), styles.Mt(2)),
	),
)
