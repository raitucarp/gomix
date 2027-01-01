package statistic

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the statistic's default look. Apps can extend it.
var recipe = ui.NewRecipe("statistic",
	ui.RecipeBase(
		ui.RootStyle(styles.Flex(), styles.FlexCol(), styles.Gap(1), styles.Relative(), styles.Grow(), styles.M(0)),
		ui.PartStyle(partLabel, styles.Flex(), styles.ItemsCenter(), styles.Gap(1), styles.TextColor(ui.TokenInkSoft), styles.TextSm()),
		ui.PartStyle(partValueText,
			styles.Flex(), styles.ItemsBaseline(), styles.Gap(1), styles.M(0), styles.FontSemibold(), styles.TabularNums(),
			styles.TextColor(ui.TokenInk), styles.LeadingNone(),
		),
		ui.PartStyle(partValueUnit, styles.TextColor(ui.TokenInkSoft), styles.FontNormal(), styles.TextSm()),
		ui.PartStyle(partHelpText, styles.Flex(), styles.ItemsCenter(), styles.Gap(1), styles.M(0), styles.TextColor(ui.TokenInkSoft), styles.TextXs()),
		ui.PartStyle(partIndicator,
			styles.InlineFlex(), styles.ItemsCenter(), styles.GapBy(value.Rem(0.125)), styles.FontMedium(), styles.TextColor(ui.TokenPaletteInk),
		),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.PartStyle(partValueText, styles.TextXl())),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.PartStyle(partValueText, styles.Text2xl())),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.PartStyle(partValueText, styles.Text3xl())),

	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
