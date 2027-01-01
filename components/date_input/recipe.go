package dateinput

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// fieldStyle is the look shared by the native input and the segments'
// group, so both modes look alike.
var fieldStyle = []styles.ApplyProp{
	styles.InlineFlex(), styles.ItemsCenter(), styles.Px(3), styles.RoundedMd(), styles.TextColor(ui.TokenInk), styles.BgColor(ui.TokenSurface),
	styles.OutlineNone(), styles.Transition(), styles.TabularNums(),
	ui.StateInvalid(styles.BorderColor(ui.TokenEdgeError)),
	styles.In(styles.SelectorParam("[data-invalid]"), styles.BorderColor(ui.TokenEdgeError)),
	styles.In(styles.SelectorParam("[data-disabled]"), styles.Opacity(value.Number(0.5)), styles.CursorNotAllowed()),
}

// recipe is the date input's default look. Apps can extend it.
var recipe = ui.NewRecipe("date-input",
	ui.RecipeBase(
		ui.RootStyle(styles.InlineFlex(), styles.FlexCol(), styles.Gap(2)),
		ui.PartStyle(partLabel, styles.TextSm(), styles.FontMedium(), styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partInput, append(fieldStyle,
			styles.FocusVisible(styles.OutlineSolid(), styles.OutlineOffset(value.Px(-1)), styles.OutlineColor(ui.TokenPaletteHalo)),
		)...),
		ui.PartStyle(partControl, append(fieldStyle, styles.Gap(1),
			styles.FocusWithin(styles.OutlineSolid(), styles.OutlineOffset(value.Px(-1)), styles.OutlineColor(ui.TokenPaletteHalo)),
		)...),
		ui.PartStyle(partSegment,
			styles.Px(1), styles.RoundedSm(), styles.TextCenter(), styles.CaretTransparent(), styles.OutlineNone(),
			styles.Focus(styles.BgColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill)),
			styles.Data(styles.SelectorParam("placeholder-shown"), styles.TextColor(ui.TokenInkFaint)),
		),
		ui.PartStyle(partSeparator, styles.TextColor(ui.TokenInkSoft)),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Outline),
		ui.PartStyle(partInput, styles.Border(), styles.BorderColor(ui.TokenEdge)),
		ui.PartStyle(partControl, styles.Border(), styles.BorderColor(ui.TokenEdge)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.PartStyle(partInput, styles.Border(), styles.BorderColor(ui.TokenSurfaceTint), styles.BgColor(ui.TokenSurfaceTint)),
		ui.PartStyle(partControl, styles.Border(), styles.BorderColor(ui.TokenSurfaceTint), styles.BgColor(ui.TokenSurfaceTint)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Flushed),
		ui.PartStyle(partInput, styles.BorderB(), styles.BorderColor(ui.TokenEdge), styles.RoundedNone(), styles.Px(0)),
		ui.PartStyle(partControl, styles.BorderB(), styles.BorderColor(ui.TokenEdge), styles.RoundedNone(), styles.Px(0)),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeXs),
		ui.PartStyle(partInput, styles.H(8), styles.TextXs()),
		ui.PartStyle(partControl, styles.H(8), styles.TextXs()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.PartStyle(partInput, styles.H(9), styles.TextSm()),
		ui.PartStyle(partControl, styles.H(9), styles.TextSm()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.PartStyle(partInput, styles.H(10), styles.TextSm()),
		ui.PartStyle(partControl, styles.H(10), styles.TextSm()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeLg),
		ui.PartStyle(partInput, styles.H(11), styles.TextBase()),
		ui.PartStyle(partControl, styles.H(11), styles.TextBase()),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Outline)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
