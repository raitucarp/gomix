package splitter

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the splitter's default look. Apps can extend it.
var recipe = ui.NewRecipe("splitter",
	ui.RecipeBase(
		ui.RootStyle(styles.Flex(), styles.WFull(), styles.HFull(), styles.MinH(0), styles.Data(styles.SelectorParam("dragging"), styles.SelectNone())),
		ui.PartStyle(partPanel, styles.Basis(value.Number(0)), styles.Shrink(), styles.MinW(0), styles.MinH(0), styles.OverflowAuto()),
		ui.PartStyle(partResizeTrigger,
			styles.Relative(), styles.FlexNone(), styles.Flex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.TouchNone(),
			styles.BgColor(ui.TokenEdge), styles.OutlineNone(),
			styles.Hover(styles.BgColor(ui.TokenEdgeStrong)),
			styles.FocusVisible(styles.BgColor(ui.TokenPaletteFill)),
			styles.Data(styles.SelectorParam("disabled"), styles.CursorDefault(), styles.BgColor(ui.TokenEdgeSoft)),
		),
		ui.PartStyle(partIndicator, styles.FlexNone(), styles.RoundedFull(), styles.BgColor(ui.TokenEdgeStrong), styles.Border(), styles.BorderColor(ui.TokenSurface)),
	),

	ui.RecipeVariant(ui.KeyOrientation, string(ui.OrientationHorizontal),
		ui.RootStyle(styles.FlexRow()),
		ui.PartStyle(partResizeTrigger, styles.WPx(), styles.MxBy(value.Px(-1)), styles.Z(1), styles.CursorColResize()),
		ui.PartStyle(partIndicator, styles.W(1), styles.H(6)),
	),
	ui.RecipeVariant(ui.KeyOrientation, string(ui.OrientationVertical),
		ui.RootStyle(styles.FlexCol()),
		ui.PartStyle(partResizeTrigger, styles.HPx(), styles.MyBy(value.Px(-1)), styles.Z(1), styles.CursorRowResize()),
		ui.PartStyle(partIndicator, styles.W(6), styles.H(1)),
	),

	ui.RecipeDefault(ui.KeyOrientation, string(ui.OrientationHorizontal)),
)
