package calendar

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// navigationStyle is the look of the previous and next month buttons.
var navigationStyle = []styles.ApplyProp{
	styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.RoundedMd(), styles.CursorPointer(),
	styles.TextColor(ui.TokenInkSoft), styles.BgColor(ui.TokenSurface),
	styles.Hover(styles.BgColor(ui.TokenSurfaceTint), styles.TextColor(ui.TokenInk)),
	styles.FocusVisible(styles.OutlineSolid(), styles.OutlineOffset(value.Px(1)), styles.OutlineColor(ui.TokenPaletteHalo)),
	styles.Disabled(styles.Opacity(value.Number(0.4)), styles.CursorNotAllowed()),
}

// recipe is the calendar's default look. Apps can extend it.
var recipe = ui.NewRecipe("calendar",
	ui.RecipeBase(
		ui.RootStyle(styles.InlineFlex(), styles.FlexCol(), styles.Gap(2), styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partHeader, styles.Flex(), styles.ItemsCenter(), styles.JustifyBetween(), styles.Gap(2)),
		ui.PartStyle(partHeading, styles.FontSemibold(), styles.TextCenter(), styles.Grow()),
		ui.PartStyle(partPrevious, append(navigationStyle, styles.Rtl(styles.Rotate(180)))...),
		ui.PartStyle(partNext, append(navigationStyle, styles.Rtl(styles.Rotate(180)))...),
		ui.PartStyle(partGrid, styles.BorderCollapse(), styles.TableFixed()),
		ui.PartStyle(partWeekday, styles.FontMedium(), styles.TextXs(), styles.TextColor(ui.TokenInkSoft), styles.TextCenter(), styles.Pb(1)),
		ui.PartStyle(partCell, styles.P(0), styles.TextCenter()),
		ui.PartStyle(partDay,
			styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.RoundedMd(), styles.CursorPointer(),
			styles.BgColor(ui.TokenSurface), styles.TextColor(ui.TokenInk), styles.Transition(),
			styles.Hover(styles.BgColor(ui.TokenSurfaceTint)),
			styles.FocusVisible(styles.OutlineSolid(), styles.OutlineOffset(value.Px(1)), styles.OutlineColor(ui.TokenPaletteHalo)),
			styles.Data(styles.SelectorParam("outside-month"), styles.TextColor(ui.TokenInkFaint)),
			styles.Data(styles.SelectorParam("today"), styles.FontBold(), styles.Underline(), styles.UnderlineOffset(4)),
			styles.Data(styles.SelectorParam("in-range"), styles.BgColor(ui.TokenPaletteSurfaceSoft), styles.RoundedNone()),
			styles.Data(styles.SelectorParam("range-start"), styles.RoundedSMd()),
			styles.Data(styles.SelectorParam("range-end"), styles.RoundedEMd()),
			styles.Data(styles.SelectorParam("disabled"), styles.Opacity(value.Number(0.4)), styles.CursorNotAllowed(), styles.LineThrough(), styles.Hover(styles.BgColor(ui.TokenSurface))),
			styles.In(styles.SelectorParam("[data-hide-outside-days]"), styles.Data(styles.SelectorParam("outside-month"), styles.Invisible())),
		),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Solid),
		ui.PartStyle(partDay, ui.StateSelected(styles.BgColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill), styles.Hover(styles.BgColor(ui.TokenPaletteFillHover)))),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.PartStyle(partDay, ui.StateSelected(styles.BgColor(ui.TokenPaletteSurfaceTint), styles.TextColor(ui.TokenPaletteInk))),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Outline),
		ui.PartStyle(partDay, ui.StateSelected(styles.Ring(value.Px(2)), styles.RingColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteInk))),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.RootStyle(styles.TextXs()),
		ui.PartStyle(partDay, styles.W(8), styles.H(8)),
		ui.PartStyle(partPrevious, styles.W(7), styles.H(7)),
		ui.PartStyle(partNext, styles.W(7), styles.H(7)),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.RootStyle(styles.TextSm()),
		ui.PartStyle(partDay, styles.W(10), styles.H(10)),
		ui.PartStyle(partPrevious, styles.W(8), styles.H(8)),
		ui.PartStyle(partNext, styles.W(8), styles.H(8)),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeLg),
		ui.RootStyle(styles.TextBase()),
		ui.PartStyle(partDay, styles.W(12), styles.H(12)),
		ui.PartStyle(partPrevious, styles.W(10), styles.H(10)),
		ui.PartStyle(partNext, styles.W(10), styles.H(10)),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Solid)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
