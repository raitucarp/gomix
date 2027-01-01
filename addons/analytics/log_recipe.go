package analytics

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
)

// logRecipe is the look of Log: a list of lines in a monospaced face.
// Apps can extend it.
var logRecipe = ui.NewRecipe("analytics-log",
	ui.RecipeBase(
		ui.RootStyle(
			styles.Flex(), styles.FlexCol(), styles.Gap(1), styles.P(3), styles.M(0),
			styles.ListNone(), styles.FontMono(), styles.TextXs(),
			styles.BgColor(ui.TokenSurfaceTint), styles.TextColor(ui.TokenInk), styles.RoundedMd(),
			styles.MinH(16), styles.OverflowAuto(),
		),
	),
)
