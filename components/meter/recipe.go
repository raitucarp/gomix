package meter

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the meter's default look. Apps can extend it.
var recipe = ui.NewRecipe("meter",
	ui.RecipeBase(
		// In forced-colours mode every level of the value takes the highlight
		// colour on a framed track, so the value stays visible.
		ui.PartStyle(partTrack, ui.ForcedColorsKeep(
			styles.BgColor(value.SystemCanvas), styles.Border(), styles.BorderColor(value.SystemCanvasText),
			styles.CSSProperty(tokenOptimum.Property(), value.SystemHighlight.Value()),
			styles.CSSProperty(tokenSuboptimum.Property(), value.SystemHighlight.Value()),
			styles.CSSProperty(tokenCritical.Property(), value.SystemHighlight.Value()),
		)),
		ui.RootStyle(styles.Flex(), styles.FlexWrap(), styles.ItemsCenter(), styles.JustifyBetween(), styles.GapX(2), styles.GapY(1), styles.WFull()),
		ui.PartStyle(partLabel, styles.FontMedium(), styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partValueText, styles.TextColor(ui.TokenInkSoft), styles.TabularNums()),
		ui.PartStyle(partTrack,
			styles.Block(), styles.WFull(), styles.AppearanceNone(), styles.BorderNone(), styles.OverflowHidden(), styles.Rounded(value.Literal("9999px")),
			styles.BgColor(ui.TokenSurfaceTint),
			styles.CSSProperty(tokenOptimum.Property(), ui.TokenPaletteFill.Var()),
			styles.CSSProperty(tokenSuboptimum.Property(), ui.TokenInkWarning.Var()),
			styles.CSSProperty(tokenCritical.Property(), ui.TokenInkError.Var()),
		),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Outline)),
	ui.RecipeVariant(ui.KeyVariant, string(Subtle), ui.PartStyle(partTrack, styles.BgColor(ui.TokenPaletteSurfaceTint))),

	ui.RecipeVariant(ui.KeySize, string(SizeXs), ui.RootStyle(styles.TextXs()), ui.PartStyle(partTrack, styles.HValueBy(value.Rem(0.375)))),
	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.RootStyle(styles.TextXs()), ui.PartStyle(partTrack, styles.H(2))),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.RootStyle(styles.TextSm()), ui.PartStyle(partTrack, styles.HValueBy(value.Rem(0.625)))),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.RootStyle(styles.TextSm()), ui.PartStyle(partTrack, styles.H(3))),
	ui.RecipeVariant(ui.KeySize, string(SizeXl), ui.RootStyle(styles.TextBase()), ui.PartStyle(partTrack, styles.H(4))),

	ui.RecipeDefault(ui.KeyVariant, string(Outline)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),

	ui.RecipeStylesheet(stylesheet),
)
