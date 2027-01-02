package progress_circle

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the progress circle's default look. Apps can extend it.
var recipe = ui.NewRecipe("progress-circle",
	ui.RecipeBase(
		// In forced-colours mode the range keeps the highlight colour on a grey
		// track, so the value stays visible.
		ui.PartStyle(partTrack, ui.ForcedColorsKeep(styles.StrokeColor(value.SystemGrayText))),
		ui.PartStyle(partRange, ui.ForcedColorsKeep(styles.StrokeColor(value.SystemHighlight))),
		ui.RootStyle(styles.InlineFlex(), styles.ItemsCenter(), styles.Gap(2)),
		ui.PartStyle(partCircle, styles.Relative(), styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.FlexNone()),
		ui.PartStyle(partSvg,
			styles.WFull(), styles.HFull(),
			styles.In(styles.SelectorParam("[data-scope=progress-circle][data-part=root][data-state=indeterminate]"), styles.AnimateSpin()),
		),
		ui.PartStyle(partTrack, styles.StrokeColor(ui.TokenSurfaceTint)),
		ui.PartStyle(partRange, styles.StrokeColor(ui.TokenPaletteFill), styles.Transition(), styles.Duration(300)),
		ui.PartStyle(partValueText, styles.Absolute(), styles.FontMedium(), styles.TextColor(ui.TokenInk), styles.TabularNums()),
		ui.PartStyle(partLabel, styles.FontMedium(), styles.TextColor(ui.TokenInk)),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeXs),
		ui.RootStyle(styles.TextXs()), ui.PartStyle(partCircle, styles.W(6), styles.H(6)), ui.PartStyle(partSvg, styles.Stroke(14)),
		ui.PartStyle(partValueText, styles.Hidden()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.RootStyle(styles.TextXs()), ui.PartStyle(partCircle, styles.W(8), styles.H(8)), ui.PartStyle(partSvg, styles.Stroke(12)),
		ui.PartStyle(partValueText, styles.TextSizeBy(value.Rem(0.5))),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.RootStyle(styles.TextSm()), ui.PartStyle(partCircle, styles.W(10), styles.H(10)), ui.PartStyle(partSvg, styles.Stroke(10)),
		ui.PartStyle(partValueText, styles.TextSizeBy(value.Rem(0.625))),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeLg),
		ui.RootStyle(styles.TextSm()), ui.PartStyle(partCircle, styles.W(12), styles.H(12)), ui.PartStyle(partSvg, styles.Stroke(10)),
		ui.PartStyle(partValueText, styles.TextXs()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeXl),
		ui.RootStyle(styles.TextBase()), ui.PartStyle(partCircle, styles.W(16), styles.H(16)), ui.PartStyle(partSvg, styles.Stroke(9)),
		ui.PartStyle(partValueText, styles.TextSm()),
	),

	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
