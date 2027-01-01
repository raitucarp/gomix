package action_bar

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the action bar's default look. Apps can extend it.
//
// The positioner is the popover element, fixed to the bottom of the
// page; the content part inside it is the bar.
var recipe = ui.NewRecipe("action-bar",
	ui.RecipeBase(
		ui.RootStyle(styles.Contents()),
		ui.PartStyle(partPositioner,
			styles.Border(value.Number(0)), styles.P(0), styles.BgTransparent(), styles.TextColor(ui.TokenInk), styles.OverflowVisible(),
			styles.TopAuto(), styles.Bottom(4), styles.MaxWNone(),
			styles.TransitionOpacity(), styles.Duration(200),
			styles.Open(styles.Opacity(value.Number(1))),
			styles.Starting(styles.Open(styles.Opacity(value.Number(0)))),
		),
		ui.PartStyle(partContent,
			styles.Flex(), styles.ItemsCenter(), styles.Gap(3), styles.Px(3), styles.Py(2),
			styles.BgColor(ui.TokenSurfaceCard), styles.Border(), styles.BorderColor(ui.TokenEdge), styles.RoundedLg(), styles.ShadowLg(),
			styles.TextSm(),
		),
		ui.PartStyle(partSelection,
			styles.InlineFlex(), styles.ItemsCenter(), styles.H(8), styles.Px(3), styles.Gap(1),
			styles.Border(), styles.BorderColor(ui.TokenEdge), styles.BorderDashed(), styles.RoundedMd(), styles.FontMedium(), styles.WhitespaceNowrap(),
		),
		ui.PartStyle(partSelectionCount, styles.TabularNums()),
		ui.PartStyle(partSeparator, styles.Block(), styles.W(0), styles.H(5), styles.Border(value.Number(0)), styles.BorderS(), styles.BorderColor(ui.TokenEdge)),
		ui.PartStyle(partCloseTrigger,
			styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.W(8), styles.H(8), styles.RoundedMd(),
			styles.Border(value.Number(0)), styles.BgTransparent(), styles.TextColor(ui.TokenInkSoft), styles.CursorPointer(),
			styles.Hover(styles.BgColor(ui.TokenSurfaceTint), styles.TextColor(ui.TokenInk)),
			styles.FocusVisible(styles.OutlineColor(ui.TokenPaletteHalo)),
		),
	),

	ui.RecipeVariant(keyPlacement, string(PlacementBottomStart),
		ui.PartStyle(partPositioner, styles.EndAuto(), styles.Start(4)),
	),
	ui.RecipeVariant(keyPlacement, string(PlacementBottomEnd),
		ui.PartStyle(partPositioner, styles.StartAuto(), styles.End(4)),
	),

	ui.RecipeDefault(keyPlacement, string(PlacementBottom)),
)
