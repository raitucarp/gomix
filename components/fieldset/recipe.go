package fieldset

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the fieldset's default look. Apps can extend it.
var recipe = ui.NewRecipe("fieldset",
	ui.RecipeBase(
		ui.RootStyle(styles.Flex(), styles.FlexCol(), styles.WFull(), styles.MinW(0), styles.M(0), styles.P(0), styles.Border(value.Number(0))),
		ui.PartStyle(partLegend,
			styles.P(0), styles.FontMedium(), styles.TextColor(ui.TokenInk),
			ui.StateDisabled(styles.Opacity(value.Number(0.5))),
			styles.In(styles.SelectorParam("fieldset:disabled"), styles.Opacity(value.Number(0.5))),
		),
		ui.PartStyle(partHelperText, styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partErrorText,
			styles.InlineFlex(), styles.ItemsCenter(), styles.Gap(1), styles.FontMedium(), styles.TextColor(ui.TokenInkError),
			styles.Is(styles.SelectorParam("[hidden]"), styles.Hidden()),
		),
		ui.PartStyle(partContent, styles.Flex(), styles.FlexCol(), styles.WFull()),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.RootStyle(styles.Gap(1)),
		ui.PartStyle(partLegend, styles.TextSm()),
		ui.PartStyle(partHelperText, styles.TextXs()),
		ui.PartStyle(partErrorText, styles.TextXs()),
		ui.PartStyle(partContent, styles.Gap(3), styles.Mt(2)),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.RootStyle(styles.Gap(1)),
		ui.PartStyle(partLegend, styles.TextSm()),
		ui.PartStyle(partHelperText, styles.TextSm()),
		ui.PartStyle(partErrorText, styles.TextSm()),
		ui.PartStyle(partContent, styles.Gap(4), styles.Mt(3)),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeLg),
		ui.RootStyle(styles.Gap(1)),
		ui.PartStyle(partLegend, styles.TextBase()),
		ui.PartStyle(partHelperText, styles.TextBase()),
		ui.PartStyle(partErrorText, styles.TextBase()),
		ui.PartStyle(partContent, styles.Gap(5), styles.Mt(4)),
	),

	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
