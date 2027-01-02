package datepicker

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the date picker's default look; the date inputs and the
// calendar bring their own. Apps can extend it.
var recipe = ui.NewRecipe("date-picker",
	ui.RecipeBase(
		ui.RootStyle(styles.InlineFlex(), styles.FlexCol(), styles.Gap(2)),
		ui.PartStyle(partLabel, styles.TextSm(), styles.FontMedium(), styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partControl, styles.InlineFlex(), styles.ItemsCenter(), styles.Gap(2)),
		ui.PartStyle(partRangeSeparator, styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partTrigger,
			styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.RoundedMd(), styles.CursorPointer(),
			styles.Border(), styles.BorderColor(ui.TokenEdge), styles.BgColor(ui.TokenSurface), styles.TextColor(ui.TokenInkSoft),
			styles.Hover(styles.BgColor(ui.TokenSurfaceTint), styles.TextColor(ui.TokenInk)),
			styles.FocusVisible(styles.OutlineSolid(), styles.OutlineOffset(value.Px(1)), styles.OutlineColor(ui.TokenPaletteHalo)),
			styles.Disabled(styles.Opacity(value.Number(0.5)), styles.CursorNotAllowed()),
		),
		ui.PartStyle(partContent,
			styles.InsetAuto(), styles.Mt(1), styles.P(3), styles.Gap(3),
			styles.BgColor(ui.TokenSurfaceCard), styles.TextColor(ui.TokenInk), styles.Border(), styles.BorderColor(ui.TokenEdge), styles.RoundedLg(), styles.ShadowLg(),
			styles.Is(styles.SelectorParam(":popover-open"), styles.Flex()),
		),
		ui.PartStyle(partPresets, styles.Flex(), styles.FlexCol(), styles.Gap(1), styles.Pe(3), styles.BorderE(), styles.BorderColor(ui.TokenEdge)),
		ui.PartStyle(partPreset,
			styles.Px(3), styles.Py(1), styles.RoundedMd(), styles.TextSm(), styles.TextStart(), styles.CursorPointer(), styles.BgColor(ui.TokenSurfaceCard), styles.TextColor(ui.TokenInk),
			styles.Hover(styles.BgColor(ui.TokenSurfaceTint)),
			styles.Aria(styles.SelectorParam("pressed=true"), styles.BgColor(ui.TokenPaletteSurfaceSoft), styles.TextColor(ui.TokenPaletteInk)),
			styles.FocusVisible(styles.OutlineSolid(), styles.OutlineOffset(value.Px(-1)), styles.OutlineColor(ui.TokenPaletteHalo)),
		),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeXs), ui.PartStyle(partTrigger, styles.W(8), styles.H(8))),
	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.PartStyle(partTrigger, styles.W(9), styles.H(9))),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.PartStyle(partTrigger, styles.W(10), styles.H(10))),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.PartStyle(partTrigger, styles.W(11), styles.H(11))),

	ui.RecipeDefault(ui.KeyVariant, string(Outline)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
